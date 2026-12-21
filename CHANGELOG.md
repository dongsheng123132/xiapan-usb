# 更新日志

## PicoClaw u-pico.2 升级 · 2026-12-21

- **安全/数据修复回补**（不换 v0.3.1 基线）：`f5b2ce7` launcher setup 跨站拒绝、`9721c36`+`ff247b6` exec deny 规则不被自定义 allow 绕过、`8f891d5`+`a680d8f` write_file 不再引导破坏性覆盖、`994c0ae` Anthropic 历史 tool_use 解析、`c4fb7a2` `/clear` 路由清理；补丁在 `scripts/picoclaw-patches/`，由 `scripts/build-picoclaw-pinned.py` 按固定顺序应用。
- **依赖/工具链**：Go 1.27.5、`go 1.25.12` 指令、`golang.org/x/text v0.39.0`、`golang.org/x/crypto v0.53.0`。
- **重建产物**：三平台 core/launcher（Windows x64 / macOS arm64 / macOS x64）重新构建，`catalog/picoclaw.json` 已更新 hash 与 `distribution: u-pico.2`；`scripts/build-picoclaw-pinned.py` 增加 Go 版本门槛与补丁 marker。
- **两台 Windows 电脑复测**：pc-6606 / pc-6946 上 0.5.9 + u-pico.2 baseline 33/33、mock 模型聊天 10/10、launcher 启动 + 跨站 setup 403 全通过；缓存核心 hash `8d49a71c…`。

## 0.5.9-portable-preview · 2026-12-21

**来源：2026-12-20 审计 + 两台 Windows 电脑 u-link 实测回归（本轮修复范围见 `.cache/audit/0.5.9-SPEC.md`）。**

- **发行物**：Windows 单平台包 `xiapan-usb-0.5.9-preview-windows-x64.zip`（26,533,421 B，SHA-256 `415aafaab85ee2ee20a745b8914c255407b3c90a5fbeb80bb1baec76cf50c1d4`）；通用包 `xiapan-usb-0.5.9-universal.zip`（51,215,544 B，SHA-256 `367baa3a2394eb069008689ba4f48e784aa03bd3e721696333666f2dc07daf50`）。均含 PicoClaw v0.3.1-u-pico.2、Go 1.27.5 主程序。
- **凭证明文**：覆盖凭证文件（`data/wallet/device.json`、`data/settings/model.json`）前先净化备份（不含 apiKey/pendingKey/pendingFrom/api_key）；`.security.yml` 不再备份；清除/轮换/改地址后清理旧 key 的历史备份；`saveChat` 不再写全量历史备份。
- **安全边界**：`workspace.files` 仅允许项目内目录；`requireBuiltinTool` 纳入便携工具并按平台过滤；MCP 缓存按请求参数区分且 initialize 清空；孤儿 Gateway 归属根补 `app/runtime/picoclaw`；保存设置/钱包时若 AI 正在运行则延迟重启；Windows 进程检测固定系统 PowerShell 并强制 UTF-8/数组。
- **产品范围**：按 PRODUCT 移除 U-Claw/U-DSH 6 条 portable 条目（Windows 9 款/ Mac 0 款），打包不再复制 `app/portable-apps`；验收脚本恢复 9 款口径。
- **构建/发布**：源码指纹纳入 `skills/**`、`scripts/**` 并排除 `__pycache__`/`.pyc`/`.DS_Store`/`._*`，Python 与 PowerShell 同步；`make-release-zip.py` 写完整 Unix 权限位（`0o100755`/`0o100644`）、原子写出、拒绝符号链接；CI 固定 Go 1.27.5、Linux race、release tools 测试。
- **前端**：模型设置保存后更新 revision（改地址 warning → 补 Key 再保存不再必然冲突）；`confirm()` 固定 sid/version；`send()` 在 `chat.read` 完成后才解锁输入。
- **文档**：版本统一 0.5.9-portable-preview；README 下载表更新为 0.5.9 实测 SHA-256；Go 发版要求 1.27.5+；修复过期 CI/验证口径。
- **未包含（下一阶段）**：真实钱包付款/真实云模型/实体 U 盘热插拔验收；macOS 未签名未公证，Intel Mac 与 Finder 首次信任仍待验证。

## 0.5.8 发行修正 · 2026-11-02

**跨平台解压修复（0.5.8 包本身没变，只修包）**

- 问题：0.5.8 的 Windows zip 条目名带反斜杠（`虾盘-u-claw-lite-0.5.8-windows-x64\app\runtime\...`），Windows 资源管理器能解，macOS/Linux 的 unzip 报 `Illegal byte sequence`。来源是 Windows 侧旧版 `Compress-Archive` / 资源管理器压缩。
- 修复：用新的 `scripts/make-release-zip.py` 重打包，条目分隔符统一 `/`、文件名 UTF-8；包内文件逐字节不变（26 个条目、29,876,037 B）。
- 站点同步：下载包与 `.sha256` 一起替换，页面 SHA-256 更新为 `a3b27987fde8fe8026661227b0c161e7097d7cccaaa6e1d3dbb18abff9615166`。

**发行形态（同日决定）**

- 默认发布物 = 程序本体 zip（29.9 MB，含 PicoClaw 引擎与完整界面），**不再制作 3 GB 级整盘母盘**。
- 第三方工具 / 驱动 / 离线模型改为按需下载，随包只留清单（见 `docs/DISTRIBUTION.md` 新增「发行包形态」）。

**产品页定位**

- `usb.u-claw.org.cn` 文案从「轻量维护预览版」改为「全功能随身 AI」：对话、项目与文件、图片与粘贴、作图配乐、电脑体检与维护同属一包；维护只是其中一项能力。

## 0.5.8-portable-preview · 2026-11-01

回到「虾盘 lite 为主界面」的形态，并修掉多对话锁死。

**产品定位**

- 改名「虾盘 u-claw lite」：lite 聊天是主界面，完整 PicoClaw 作为右上角可选的进阶工作台（原样保留、不改）。
- 撤销上一版「主入口跳 PicoClaw」的交互——那会让用户困惑，改为 lite 聊天默认可用。

**多对话**

- 对话运行中不再锁死全局：可以边等回答边「新对话」、切换历史会话，运行状态按会话隔离，互不打断。
- 停止按钮、停止后重发不丢消息（版本冲突修复）继续保留。

**文件与粘贴**

- 粘贴/上传图片：未选项目时明确提示「请先选择项目文件夹」并自动打开选择器，不再静默失败。
- 上传/粘贴守卫改为按当前会话判断，别的对话在跑时不再误拦。

**作图/音乐**

- 随盘内置 aigc 技能（gen-image / gen-music / gen-bgm），聊天里说「画图 / 作曲」会调虾盘云；作图/音乐按次扣费，需余额。

## 0.5.7-portable-preview · 2026-10-31

办公搭子体验 + 全盘项目 + 真实上传。相对 0.5.6 的变化：

**界面与交互**

- 办公搭子布局：侧栏顶部「新对话」，中部「项目·随盘」（项目下挂它的对话），底部设备钱包充值与模型设置；右上维护工具下拉、完整 PicoClaw、语言切换。
- 项目目录选择器：直接打开主目录，隐藏点开头文件夹；「这台电脑」可切换本机所有磁盘/卷（Windows 列出 C:/D:/E:/X:/Y:，macOS 列出主目录/根目录/外接卷）。
- 窄屏英文顶栏横向溢出修复。

**项目与文件**

- 项目工作区从「仅盘内目录」改为可指向电脑任意磁盘目录，换电脑路径缺失标「本机不可用」可重选。
- 真实文件上传（multipart，≤200 MiB，落盘到所选项目，同名自动 `-1` 不覆盖，防路径穿越）；输入框粘贴图片保存。
- 引用盘内文件（只写路径上下文，不上传内容）。

**完整 PicoClaw**

- 无钱包也能打开完整官方界面（受限模式），聊天与 `pico.start` 仍要求凭据；损坏钱包保留原文件不被覆盖。

**验证**

- `go vet` + `go test` + `-race` 通过；Windows/macOS 交叉编译通过。
- Windows 与 macOS 实体 exFAT U 盘冒烟通过（从盘启动、跨盘建项目、上传落盘、同名不覆盖、语言持久化）。
- 真实云端模型文件读写、持久记忆写入与全新对话召回、重启/换盘迁移接续实测通过。
- 100 并发项目 + 100 会话 + 同名并发上传 + 设置并发保存的隔离压力回归 0 缺陷。

**已知边界**（不把已实现当成已验证）

- 图片目前保存为文件并把路径交给 AI，尚未单独验收「模型真正看懂图片内容」。
- 同一块实体盘在两台实体电脑之间的拔插接续、Windows 真实云端模型调用仍未做完整双机验收。
- 对话列表只显示最近 60 条（会话均在盘上，`chat.read` 可读）。

## 0.5.6-portable-preview · 2026-10-31

收口版本：把 9 月底以来一直在分支上跑的「随身 AI 优盘」主线合并回 `main`，公开仓从此和实际发货的母盘一致。

### 相对上一个公开 Release（v0.5.0-preview）的变化

**产品方向回归**

- `main` 上 2026-10-04 的「公司网管工具箱」改道不再作为主线，说明文档存档在 [docs/archive/2026-10-04-网管版-0.5.0](docs/archive/2026-10-04-网管版-0.5.0/README.md)，代码仍可按文中提交号从 git 历史取回。
- 产品定位回到：随身 AI + 钱包随盘 + 程序缓存 + 断网应急 + 电脑维护工具包。

**随盘 AI**

- 新增 U-Claw（OpenClaw 便携版）与 U-DSH（DeepSeek Harness 便携版）两个随盘应用，Windows 与 Mac 都能从页面直接启动，会话与凭据都在盘内。
- 两个随盘应用都自带 node 运行时，首次使用免联网；Windows 与 Mac 共用 exFAT 盘。

**界面**

- 轻量首页整体改为浅色，去掉深色大屏、英文装饰和渐变发光。
- 首页与「完整 PicoClaw」共用同一个受管理的持久 Gateway；关掉浏览器页不会停掉网关，退出前请用「退出」。
- macOS 适配：首页示例、维护入口、网络检查文案按宿主系统切换。

**可靠性修复**

- 启动前检测并清理孤儿 PicoClaw 进程，避免端口被占后连不上。
- 凭据重启时先停掉本程序拥有的 Mac 网关，不再出现重启后凭证丢失。
- 宿主缓存：PicoClaw 可执行文件从本机缓存运行，减少 U 盘重复读；密钥、钱包和工作文件不进缓存。
- 第三方 API Key「填了不识别」的三处体验问题修复。

**老机维护**

- 随盘加入 Dism++、VC++ 2015-2022 运行库、.NET Framework 4.8 离线安装器和离线网卡驱动（Win8 实测可救）。

**工程**

- 版本号 0.5.5 → 0.5.6。
- 打包脚本修 Windows PowerShell 5.1 中文文件名（UTF-8 BOM）、launcher 与驱动资源路径。
- 新增 macOS 发布校验脚本与三平台界面试跑脚本。

### 已知边界

- 只保证**源码构建**通过；本轮没有生成新的母盘 zip，Release 不含二进制资产。要新成品请按 [docs/DEVELOPMENT.md](docs/DEVELOPMENT.md) 在 Windows 上跑打包。
- Mac：Apple Silicon 已通过 ExFAT 实体盘启动、原生文件工具、凭证重启与退出验收；Intel 与 Finder 首次信任仍待验证。
- Windows 工具不算 Mac 工具；Mac 只调用系统自带工具。
- 第二台企业电脑、真实企业网络环境与多盘轮换验收仍未完成。

### 升级

- 旧盘继续可用；换成 0.5.6 母盘时先备份盘内 `data/`（里面有 ApiKey、钱包和对话）。
- 干净母盘的 `data/` 是空的，别把自己用过的 `data/` 发给客户。

## 0.5.5-portable-preview · 2026-10-17

整合 u-claw / u-dsh 随盘 AI 与老机维护工具；修 gateway 孤儿进程、Windows PowerShell 5.1 编码与打包路径。母盘 3.2GB，整包 zip 1.4GB、lite 包 621MB。内部发盘，未发 GitHub Release。

## 0.5.0-preview · 2026-10-04

公司网管版改道（已归档）。此后主线回到随身 AI 优盘。

## 0.4.4-preview · 2026-10-03

网管精简预览版，带 Open365 引擎的网络救援。

## 0.4.x · 2026-09-30 ~ 2026-10-03

便携精灵 0.4：PicoClaw 内核、35 项工具目录、双 U 盘 exFAT/NTFS 实盘验收。
