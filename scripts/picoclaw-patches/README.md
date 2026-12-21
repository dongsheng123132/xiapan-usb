# PicoClaw v0.3.1 发行补丁（u-pico.2）

以下 upstream 补丁在 `scripts/build-picoclaw-pinned.py` 中按顺序应用到固定源码归档（SHA-256 校验通过后）：

| 顺序 | 文件 | upstream commit | 作用 |
|---|---|---|---|
| 1 | `f5b2ce7.patch` | fix: reject cross-site launcher setup requests | 官方 launcher 初始设置接口拒绝跨站请求 |
| 2 | `9721c36.patch` | fix(exec): keep deny patterns active for custom allow rules | exec 自定义 allow 不再绕过全局 deny |
| 3 | `ff247b6.patch` | fix(exec): preserve additive custom allow behavior | 修正上一条后的自定义 allow 语义 |
| 4 | `8f891d5.patch` | fix(tools): stop write_file from coaching destructive overwrite | write_file 不再引导整文件覆盖 |
| 5 | `a680d8f.patch` | fix(tools): gate write_file overwrite guidance on available tools | 按实际可用工具提示 append/edit |
| 6 | `994c0ae.patch` | fix(providers): resolve tool_use name/args from Function on reloaded history | Anthropic 历史 tool_use 400 修复 |
| 7 | `c4fb7a2.patch` | fix(agent): clear routed agent session | /clear 路由清理修复 |

另外在 `go.mod`/`go.sum` 中将 `go` 指令升到 1.25.12，并 `go get golang.org/x/text@v0.39.0 golang.org/x/crypto@v0.53.0`（upstream `49183d7`/`addaef7` 的依赖修复）；`9721c36` 会给 `pkg/providers/openai_compat/provider.go` 加一个 v0.3.1 未使用的 `log` import，构建脚本应用补丁后移除该行。正式构建需 Go ≥1.27.5。

不在本组：`bbf6893`（fallback chain，新功能，不必要）；`main` 上其余无关改动不追。
