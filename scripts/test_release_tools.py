"""Tests for the release fingerprint and archive safety helpers."""
import importlib.util
import os
import pathlib
import subprocess
import sys
import tempfile
import zipfile

ROOT = pathlib.Path(__file__).resolve().parents[1]
PACKAGE = ROOT / "scripts" / "package-portable.py"
ZIPPER = ROOT / "scripts" / "make-release-zip.py"


def load_package_module():
    spec = importlib.util.spec_from_file_location("package_portable_under_test", PACKAGE)
    module = importlib.util.module_from_spec(spec)
    assert spec.loader is not None
    spec.loader.exec_module(module)
    return module


def run_zip(source, output):
    return subprocess.run(
        [sys.executable, str(ZIPPER), str(source), str(output)],
        text=True, capture_output=True,
    )


with tempfile.TemporaryDirectory() as temporary:
    root = pathlib.Path(temporary)
    (root / "skills/demo/scripts").mkdir(parents=True)
    (root / "scripts").mkdir()
    (root / "skills/demo/scripts/x.mjs").write_text("a", encoding="utf-8")
    (root / "scripts/package-portable.py").write_text("a", encoding="utf-8")
    package = load_package_module()

    before = package.current_source_fingerprint(root)
    (root / "skills/demo/scripts/x.mjs").write_text("b", encoding="utf-8")
    assert package.current_source_fingerprint(root) != before
    before = package.current_source_fingerprint(root)
    (root / "scripts/package-portable.py").write_text("b", encoding="utf-8")
    assert package.current_source_fingerprint(root) != before

    stable = package.current_source_fingerprint(root)
    pycache = root / "scripts/__pycache__"
    pycache.mkdir()
    (pycache / "junk.pyc").write_bytes(b"junk")
    (root / "scripts/.DS_Store").write_bytes(b"junk")
    (root / "scripts/._junk").write_bytes(b"junk")
    assert package.current_source_fingerprint(root) == stable

    # Deliberately put the source under a directory named bin: executable mode
    # must be decided from the archive-relative path, not the host absolute path.
    source = root / "bin" / "src"
    source.mkdir(parents=True)
    (source / "x.command").write_text("x", encoding="utf-8")
    (source / "x.txt").write_text("x", encoding="utf-8")
    (source / "empty-data").mkdir()
    output = root / "release.zip"
    result = run_zip(source, output)
    assert result.returncode == 0, result.stderr
    with zipfile.ZipFile(output) as archive:
        assert archive.getinfo("x.command").external_attr >> 16 == 0o100755
        assert archive.getinfo("x.txt").external_attr >> 16 == 0o100644
        assert archive.getinfo("empty-data/").external_attr >> 16 == 0o040755

    linked = root / "linked"
    linked.mkdir()
    try:
        os.symlink(source / "x.txt", linked / "x.txt")
        symlink_output = root / "symlink.zip"
        result = run_zip(linked, symlink_output)
        assert result.returncode != 0
        assert not symlink_output.exists()
        assert not list(root.glob("symlink.zip.tmp-*"))
    except OSError:
        print("symlink skipped")

    bad_source = root / "bad-source"
    bad_source.mkdir()
    (bad_source / ".hidden").write_text("x", encoding="utf-8")
    # A non-link failure path that works on every platform.
    bad_output_dir = root / "missing-output-dir"
    result = run_zip(bad_source, bad_output_dir / "release.zip")
    assert result.returncode != 0
    assert not (bad_output_dir / "release.zip").exists()
    assert not list(root.glob("release.zip.tmp-*"))

print("release tools tests passed")
