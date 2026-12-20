package main

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func assertTreeOmits(t *testing.T, root, secret string) {
	t.Helper()
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.Mode().IsRegular() {
			b, readErr := os.ReadFile(path)
			if readErr != nil {
				return readErr
			}
			if strings.Contains(string(b), secret) {
				t.Fatalf("secret %q remains in %s", secret, path)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestBackupPolicyRedactsSecretsAndSkipsChat(t *testing.T) {
	root := t.TempDir()
	key := "sk-fake-backup-secret"
	if err := replaceLocalFile(root, []string{"data", "wallet", "device.json"}, []byte(`{"apiKey":"`+key+`","walletId":"w"}`)); err != nil {
		t.Fatal(err)
	}
	if err := replaceLocalFile(root, []string{"data", "wallet", "device.json"}, []byte(`{"walletId":"w2"}`)); err != nil {
		t.Fatal(err)
	}
	if err := replaceLocalFile(root, []string{"data", "chat", "session.json"}, []byte(`{"x":1}`)); err != nil {
		t.Fatal(err)
	}
	var foundSecret, foundChat bool
	filepath.Walk(filepath.Join(root, "data", "backups"), func(path string, info os.FileInfo, err error) error {
		if err == nil && info != nil && info.Mode().IsRegular() {
			b, _ := os.ReadFile(path)
			foundSecret = foundSecret || strings.Contains(string(b), key)
			foundChat = foundChat || strings.Contains(filepath.Base(path), "session")
		}
		return nil
	})
	if foundSecret || foundChat {
		t.Fatalf("secret or chat backup remained secret=%v chat=%v", foundSecret, foundChat)
	}
}

func TestPurgeSecretFromBackups(t *testing.T) {
	root := t.TempDir()
	d := filepath.Join(root, "data", "backups")
	os.MkdirAll(d, 0700)
	p := filepath.Join(d, "old.json")
	os.WriteFile(p, []byte("old-secret"), 0600)
	if err := purgeSecretFromBackups(root, "old-secret"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p); !os.IsNotExist(err) {
		t.Fatalf("backup still exists: %v", err)
	}
}

func TestBackupPolicyEndToEndActionsPurgeSecrets(t *testing.T) {
	fixtureCloud(t, func(w http.ResponseWriter, r *http.Request) { usageReply(w) })
	ctx := context.Background()
	root := t.TempDir()
	oldKey, newKey := "sk-old-end-to-end-secret", "sk-new-end-to-end-secret"
	if err := saveWallet(root, WalletState{APIKey: oldKey, WalletID: "fixture"}); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "data", "backups"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"legacy-model.json", "legacy-device.json"} {
		if err := os.WriteFile(filepath.Join(root, "data", "backups", name), []byte(`{"apiKey":"`+oldKey+`"}`), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := walletAction(ctx, root, "wallet.adopt", map[string]any{"api_key": newKey}); err != nil {
		t.Fatal(err)
	}
	if _, err := walletAction(ctx, root, "wallet.reset", map[string]any{"confirmed": true, "backed_up": true}); err != nil {
		t.Fatal(err)
	}
	assertTreeOmits(t, root, oldKey)
	assertTreeOmits(t, root, newKey)
	get, err := modelSettingsAction(ctx, root, "settings.model.get", nil)
	if err != nil {
		t.Fatal(err)
	}
	in := map[string]any{"expected_revision": get.(map[string]any)["revision"], "source": "custom", "model": "fixture/model", "base_url": "https://example.org/v1", "api_key": oldKey}
	if _, err = modelSettingsAction(ctx, root, "settings.model.save", in); err != nil {
		t.Fatal(err)
	}
	current, _ := selectedModel(root)
	if _, err = modelSettingsAction(ctx, root, "settings.model.save", map[string]any{"expected_revision": current.Revision, "source": "custom", "model": current.Model, "base_url": current.BaseURL, "clear_api_key": true}); err != nil {
		t.Fatal(err)
	}
	assertTreeOmits(t, root, oldKey)
	for _, name := range []string{"old-model.json", "old-device.json"} {
		if err := os.WriteFile(filepath.Join(root, "data", "backups", name), []byte(oldKey), 0600); err != nil {
			t.Fatal(err)
		}
	}
	current, _ = selectedModel(root)
	if _, err = modelSettingsAction(ctx, root, "settings.model.save", map[string]any{"expected_revision": current.Revision, "source": "custom", "model": current.Model, "base_url": current.BaseURL, "api_key": oldKey}); err != nil {
		t.Fatal(err)
	}
	current, _ = selectedModel(root)
	if _, err = modelSettingsAction(ctx, root, "settings.model.save", map[string]any{"expected_revision": current.Revision, "source": "custom", "model": current.Model, "base_url": current.BaseURL, "clear_api_key": true}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"old-model.json", "old-device.json"} {
		if _, statErr := os.Stat(filepath.Join(root, "data", "backups", name)); !os.IsNotExist(statErr) {
			t.Fatalf("legacy backup %s was not purged", name)
		}
	}
}

func TestSaveChatDoesNotCreateBackupsAndReadStillWorks(t *testing.T) {
	root := t.TempDir()
	s := &ChatSession{ID: uniqueID(), Messages: []ChatMessage{}}
	for i := 0; i < 5; i++ {
		if err := saveChat(root, s); err != nil {
			t.Fatal(err)
		}
	}
	matches, err := filepath.Glob(filepath.Join(root, "data", "backups", "*"+s.ID+"*"))
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 0 {
		t.Fatalf("chat backups created: %v", matches)
	}
	if result := runAction(context.Background(), root, "chat.read", map[string]any{"session_id": s.ID}); !result.OK {
		t.Fatal(result.Error)
	}
}
