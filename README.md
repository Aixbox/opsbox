<div align="center">

# opsbox

**AI Agent 的本地运维闸门 —— Agent 干活，你掌闸**

[![Release](https://img.shields.io/github/v/release/Aixbox/opsbox?logo=github)](https://github.com/Aixbox/opsbox/releases)
[![CI](https://github.com/Aixbox/opsbox/actions/workflows/ci.yml/badge.svg)](https://github.com/Aixbox/opsbox/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
![Platform](https://img.shields.io/badge/platform-Windows%20%7C%20macOS-lightgrey)

[官网](https://aixbox.github.io/opsbox/) · [交互演示](https://aixbox.github.io/opsbox/#demo) · [下载](https://aixbox.github.io/opsbox/#download) · [English](README.en.md)

</div>

opsbox 是一个 Windows / macOS 桌面应用，**无需部署服务器**，单进程跑在你自己的电脑上。
你在窗口里保管服务器连接，AI Agent（Claude Code 等）通过内置 CLI 操控服务器——
每一条命令都要过 **黑名单拦截 → 审批放行 → 全量审计** 三道闸。

- **连接由你保管**：SSH / MySQL / Redis 连接存本机 SQLite，凭证 AES-256-GCM 加密，永不下发给 Agent
- **自动打开会话**：CLI 自动唤起 opsbox，复用或新建已启用连接的终端 / 控制台。结束会话不阻止下次自动打开；要停止访问请停用连接
- **批准权在你手里**：需审批的操作由你在「待批准」面板或 Windows 通知中逐条处理，CLI 无法自批自审
- **审计可回溯**：命令、状态、耗时、退出码全量落库，输出加密存储、按天保留

技术栈：Wails v2（Go + WebView）· Gin · SQLite（modernc 纯 Go 驱动）· React 19 + HeroUI 3 + Tailwind 4。

## 使用说明

```
你 ── opsbox 窗口：添加连接 / 打开终端与控制台 / 在「待批准」面板放行或拒绝
                        │ 应用托盘常驻，本地服务 127.0.0.1:37421
AI Agent（Claude Code 等）
   │ Bash 调用 sshctl / sqlctl / redisctl（无状态、无登录、自动发现服务端口）
   ▼
opsbox 本地服务 ── 黑名单（shell 语法树 + 自定义正则）→ 审批队列 → 审计落库
   ▼
SSH / MySQL / Redis 服务器
```

**五步接入一个 Agent：**

1. 启动 opsbox，在「连接」页添加 SSH / 数据库 / Redis 连接
2. 检查连接的启用状态和审批策略；日常使用无需提前启动应用或手动打开会话
3. 右上角「AI CLI」→ 一键安装（CLI 写入 PATH，装完重开终端生效）
4. 在「连接」页底部点击**「复制给 AI Agent 的提示词」**，粘贴给 Agent 即可直接使用 CLI。提示词引导 Agent 触发交互式选择框（Ask User / User Input），详见 [CLI 使用指南](docs/cli.md)
5. 没有原生选择框时可用 `--ask-windows` 在右下角确认提交。之后在「待批准」面板或 Windows 通知中审批。可用「设置 → 发送测试通知」试用，无需连接服务器

一次典型协作（SSH 为例）：

```bash
sshctl exec prod -- df -h
# Agent 日常巡检：只读命令直接执行，退出码 0

sshctl exec prod -- "sudo systemctl restart nginx"
# 确认策略下的写操作：被拒（退出码 5）+ 返回预检令牌
# Agent 必须向你完整展示这条命令并取得确认，不得改写绕过

sshctl exec prod --confirm-token <令牌> -- "sudo systemctl restart nginx"
# 确认后原样重提 → 进入待批准队列 → 你在 opsbox 或 Windows 通知中批准 → 命令才真正执行
```

## 下载安装

从 [Releases](https://github.com/Aixbox/opsbox/releases) 下载对应平台产物，无需自己编译：

| 平台 | 免安装版 | 安装版 |
| --- | --- | --- |
| Windows | `opsbox-<版本>-windows-portable.zip`（解压即用） | `opsbox-<版本>-windows-installer.exe`（NSIS 安装向导） |
| macOS | `opsbox-<版本>-macos-portable.zip`（解压得 opsbox.app） | `opsbox-<版本>-macos.dmg`（拖拽安装） |

- macOS 包为 universal 二进制（Apple Silicon 与 Intel 通用）。
- 应用暂未做代码签名：macOS 首次打开若被 Gatekeeper 拦截，右键选「打开」，或执行 `xattr -cr /Applications/opsbox.app`；Windows 若被 SmartScreen 提示，选「仍要运行」。
- 三个运维 CLI 内嵌在应用里，安装方式见 [CLI](#cli)。

## 架构

```
opsbox.exe（单二进制）
├─ Wails 窗口：加载 frontend/dist（go:embed 内嵌）
├─ 本地 API：127.0.0.1:37421（被占用自动顺延），前端通过 Go 绑定发现端口
└─ 数据：os.UserConfigDir()/opsbox/（Windows 为 %AppData%\opsbox）
    ├─ opsbox.db      SQLite（连接、审计日志、设置）
    └─ config.json    AES-256-GCM 密钥（丢失 = 已存凭证无法解密，勿删）
```

安全模型：凭证加密落库永不下发、黑名单拦截（shell 语法树 + 自定义正则）、
audit / approve 双模式、一次性 WebSocket 票据、命令输出加密落库按天保留。
本地单用户：无登录、无 RBAC，安全边界是「本机进程 + 操作级闸门」。

## CLI

三个运维 CLI 供 AI（及人）在命令行操控本机 opsbox：执行、审计、审批都在本地服务里，CLI 无状态无登录，自动探测服务端口。审批预检协议（`--check` / `--confirm-token`，退出码 0-5）与 AI 使用指南见 [docs/cli.md](docs/cli.md)。

**安装：打开 opsbox 窗口 → 右上角「AI CLI」→ 一键安装**。CLI 内嵌在应用里：Windows 装到 `%LOCALAPPDATA%\Programs\opsbox\bin` 并写入用户 PATH（注册表）；macOS 装到 `~/.local/bin` 并在 `~/.zshenv` 写入 PATH（bash 用户需自行配置）。重开终端生效；同面板可查看状态、冲突与卸载。

## 从源码构建

### 开发

```bash
# 前端（frontend/）：先 cd 进目录，根目录的 package.json 是占位文件，没有 dev 脚本
cd frontend
pnpm install && pnpm dev        # 走 vite 代理连 127.0.0.1:37421
# 整体（根目录）：自动 npm install 前端并起 Go + 前端热更新
wails dev
wails build                     # 出包 build/bin/opsbox.exe（Windows）
```

### 打包

| 平台 | 命令 | 产物 |
| --- | --- | --- |
| Windows | `powershell -File scripts\build-all.ps1 [-Version v0.2.0] [-NSIS]` | `build/bin/opsbox.exe`；release 模式（`-NSIS`）另出安装版 `opsbox-<版本>-windows-installer.exe` + 免安装版 `opsbox-<版本>-windows-portable.zip` |
| macOS | `scripts/build-all.sh [v0.2.0]` | 安装版 `build/dmg/opsbox-<版本>-macos.dmg` + 免安装版 `build/dmg/opsbox-<版本>-macos-portable.zip`（universal：Apple Silicon + Intel） |

两个脚本都会先构建三个 CLI 内嵌进应用。macOS 构建必须在 mac 上进行（Wails 依赖 macOS SDK，无法从 Windows 交叉编译）；Windows 上拿不到 mac 时，推送 `v*` 标签即可由 GitHub Actions（`.github/workflows/release.yml`）在 windows + macos 双平台上自动出包并发布 Release。

推送 / PR 会触发 CI（`.github/workflows/ci.yml`）：`go vet`、`staticcheck`、`go test ./...`、前端 `tsc + vite` 构建，保证测试与静态检查在合并前跑过。

### 官网

[官网源码](site/) 独立于桌面端。安装 Node.js 22 与 GitHub CLI 后，在仓库根目录运行 `node site/build.mjs`，即可按最新正式版生成 `_site/`。推送到 `main`、发布 GitHub Release 或完成标签发布构建时，[Pages 工作流](.github/workflows/pages.yml) 会重新构建并部署，也可以在 Actions 中手动运行。

## 路线

- [x] 单 exe 本地运行（Wails）+ SSH 全功能（连接 / 终端 / exec / 审计 / 审批）
- [x] 执行日志页面（SSH / SQL / Redis 三模块日志审计）
- [x] SQL / Redis 运维模块（连接 / 控制台 / 日志 / 待批队列）
- [x] 本机 CLI 三件套（sshctl / sqlctl / redisctl，见 docs/cli.md）——AI 通过 Bash 调用，带审批预检协议与退出码约定
- [x] 自定义无边框标题栏（拖拽 / 双击最大化 / Aero Snap，最小化、最大化还原、关闭按钮；关闭仍按设置页「关闭窗口时」走托盘或退出）+ 系统托盘常驻（服务保持运行；托盘单击唤回窗口）+ 开机自启（托盘菜单 / 设置页开关，Windows HKCU Run / macOS LaunchAgent）+ 设置页（关窗行为：托盘 / 退出，config.json 持久化）
- [x] Windows + macOS 双平台出包，Release 同时含免安装版与安装版（Windows portable.zip / NSIS 安装包，macOS universal DMG / .app portable.zip；tag 推送由 GitHub Actions 自动发布）
- [ ] goreleaser 交叉编译

## 参与贡献

欢迎提 [Issue](https://github.com/Aixbox/opsbox/issues) 反馈问题或提 PR：

1. Fork 后从 `main` 拉功能分支
2. 提交信息遵循 Conventional Commits（`feat:` / `fix:` / `refactor:` …）
3. 提 PR 前确保 `go build ./... && go vet ./...` 与 frontend 的 `npm run build` 通过

## 免责声明

opsbox 会把 AI Agent 生成的命令**真实执行**到你的服务器和数据库上。接入 Agent 前请先理解黑名单与审批机制、确认会话范围；使用本软件产生的任何数据丢失或损失由使用者自行承担。

## 许可证

[MIT](LICENSE) © 2026 Aixbox
