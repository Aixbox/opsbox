# opsbox CLI 使用指南（AI Agent 必读）

sshctl / sqlctl / redisctl 是 opsbox 内置的三个运维 CLI，供 AI（及人）在命令行操控 SSH、数据库、Redis。执行、审计、审批全部发生在本地 opsbox 服务里，CLI 本身无状态、无登录。

## 安装

**推荐：应用内一键安装。** 打开 opsbox 窗口 → 右上角「AI CLI」→ 点击「一键安装」。CLI 由应用内嵌，安装到 `%LOCALAPPDATA%\Programs\opsbox\bin` 并写入用户 PATH，装完**重开一个终端**即可在任意目录使用。应用升级后重点一次「一键安装」即可覆盖更新；同一面板可卸载。

开发者备选（仓库内构建，日常用户无需关心）：

```powershell
# 在 opsbox 仓库根目录执行（构建 + 复制到 %LOCALAPPDATA%\Programs\opsbox\bin + 加入用户 PATH）
powershell -ExecutionPolicy Bypass -File scripts\install-cli.ps1
# 卸载
powershell -ExecutionPolicy Bypass -File scripts\uninstall-cli.ps1
```

> 若本机还装有旧平台（personal-admin）的同名 CLI（`...\Programs\padmin`），PATH 靠前的那个生效——AI CLI 面板会列出冲突目录并提供「移除旧版命令」按钮（只删旧目录里的同名 CLI，其他文件不动；目录清空则移除并从 PATH 去掉该条目）。移除后**重开终端**再验证 `sshctl --version`。

## 自动启动与会话

1. **首次配置**：运行一次新版桌面应用，添加连接并安装或覆盖升级三个 CLI。桌面应用会在用户配置目录 `opsbox/desktop.path` 记录自身路径。以后可直接运行 `sshctl exec prod -- df -h`，不必预先启动应用或手动开终端。
2. **自动启动**：CLI 先读 `opsbox/server.json`，再探测 `127.0.0.1:37421..37445` 并校验 `/healthz`。找不到服务时启动记录的程序，最多等 20 秒。本地开发或移动程序后可以指定 `OPSBOX_APP`，值为可执行文件的绝对路径（macOS 是 `.app/Contents/MacOS/` 内的程序）。`--url` 优先于 `OPSBOX_URL`，指定任一地址后不另起本地应用。
3. **自动定位**：执行、文件传输、交互终端、表结构查询与 SCAN 都会唤起窗口，切到对应模块、连接和会话；优先复用最近活跃的会话，没有才新建。`--session` 指定的终端失效或不属于目标连接时停止，不自动换到其他终端。SSH `approve` 策略下，新建终端和执行操作需要分别批准。
4. **访问范围变化**：已启用的连接可自动开会话，结束会话不再阻止下次访问。请停用不希望 Agent 使用的连接。只操作用户明确指定的目标。`connections list`、`sessions list`、`status` 和 `--check` 不创建会话；`--help` 和 `--version` 也不启动应用。

## 在 Agent 内确认操作

安装 CLI 后，在对应模块的「连接」页底部点击「复制给 AI Agent 的提示词」，粘贴给 Agent 即可，无需安装插件或配置额外服务。提示词要求 Agent 在需要你决策或确认时主动**触发交互式选择框（Ask User / User Input）**，说明选项区别和推荐理由，等待你选择后继续。

**CLI 不能强制第三方 Agent 弹窗**。Agent 自身的命令运行权限仍由该应用管理。如果当前模式没有交互控件，Windows 上可用 `--ask-windows` 请求 opsbox 的系统横幅。不要通过 PowerShell、WinForms 或脚本模拟选择框。两种交互都不可用时，说明限制并等待明确答复。

## Windows 审批通知

Windows 下默认开启，可在「设置 → Windows 审批通知」关闭。点「发送测试通知」可在右下角试用横幅，点击结果显示在设置页，不创建待批记录，也不连接服务器。若没看到横幅，请查看通知中心，并检查 Windows「设置 → 系统 → 通知 → opsbox」中的横幅权限和勿扰设置。

- **确认提交**。`sshctl exec`、`sqlctl query`、`redisctl exec` 支持 `--ask-windows`。只对预检结果为需审批的操作显示「查看详情 / 送交审批 / 取消」。点击「送交审批」后 CLI 自动继续申请会话并提交原操作，仍需最终批准。取消或等候超时不会提交。`--wait` 控制每次等待时间，提交确认最多等 5 分钟。
- **批准操作**。新进入 `pending` 的 SSH 终端、命令、文件传输、SQL 写操作和 Redis 写命令触发审批通知。点「拒绝」直接拒绝。点「批准…」会在 opsbox 内显示完整操作，点「确认批准」才会放行，取消仍保留待批状态。
- 横幅只显示操作类型、连接名和已有的审批编号，隐藏命令、SQL、路径和 Redis 参数。点击正文只查看详情。关闭横幅不会自动确认或批准。普通预检（`--check` 或退出码 5）、被拦截或直接执行的操作不会发通知。
- 按钮只在发出通知的 opsbox 实例运行期间、入队后 5 分钟内有效，已处理的请求不能重复审批。通知过期、被系统隐藏或关闭后，仍可在应用内处理待批请求。`--wait` 只控制 CLI 等待时间，不会撤销队列中的请求。

## 退出码（三个 CLI 统一，脚本据此判断）

| 码 | 含义 | AI 应对 |
|---|------|---------|
| 0 | 成功 | 继续 |
| 1 | 远端失败（命令非零退出 / SQL 报错 / Redis 错误） | 读 stderr 里的原始错误 |
| 2 | 被黑名单拦截 / 被拒绝 / 等待批准超时 / 无可用会话 | **停止，不要重试**；把原因告诉用户 |
| 3 | 超时 | 检查超时设置或远端状态 |
| 4 | 本地服务、启动路径或 API 错误 | 检查桌面程序路径、版本和日志 |
| 5 | **需要审批且尚未取得用户确认** | 走下方审批协议 |

## CLI 审批协议（AI 必读）

confirm 策略下的写操作（以及命中黑名单动态规则的命令）需要用户批准：

1. **直接执行**遇到需要确认的操作会返回退出码 5，错误输出包含原因、**预检令牌**与指引。SSH 在开终端前先预检，其他操作可由服务返回 `*_CHECK_REQUIRED`（HTTP 409）。
2. 展示目标连接、完整操作及影响。优先**触发交互式选择框（Ask User / User Input）**，提供「确认提交 / 取消」。明确确认后，原样重跑并加 `--confirm-token <令牌>`。没有原生控件时，在 Windows 上改为用 `--ask-windows` 请求用户选择，例如 `sshctl exec prod --ask-windows -- uptime`（适用于逐条审批策略）。两种参数都放在 `--` 前，二选一，去掉 `--check`。不得改写操作绕过审批。
3. `--ask-windows` 会等待用户选择并在确认后继续，无需再次提交。操作进入待批队列后，用户在 opsbox「待批准」面板或 Windows 通知中批准后才会执行。`--wait` 控制等待时间（默认 5 分钟）。
4. `--check` 只预检不执行（无副作用），可在提交前先拿判定结果与令牌。
5. CLI 不能调用 approve/reject。Windows 通知由桌面程序处理，不提供命令行批准入口。

## sshctl — SSH 运维

```
sshctl connections list                     # 列出可用连接
sshctl sessions list                        # 列出已打开的终端
sshctl exec prod -- df -h                   # 执行命令（退出码透传远端退出码）
sshctl exec prod --check -- "rm -rf /tmp/x" # 预检
sshctl exec prod --confirm-token T -- "rm -rf /tmp/x"   # 确认后重提
sshctl exec prod --timeout 120s -- "tail -n 200 /var/log/nginx/error.log"
sshctl exec prod --pty -- sudo systemctl restart nginx  # 需要 TTY 时
sshctl upload prod ./a.tgz /tmp/a.tgz       # SFTP 上传（分片 + 断点续传）
sshctl download prod /var/log/big.log ./big.log --resume
sshctl status 42 --wait 60s                 # 查看 / 继续等待某条命令
sshctl shell prod                           # 打开并接入终端（人用；AI 用 exec）
```

注意：
- 长任务不要加大 `--timeout`（上限 600s），改为 `nohup` 后台运行 + 轮询日志。
- 输出超限会被截断；需要完整输出先重定向到远端文件再分段取。

## sqlctl — MySQL / PostgreSQL

```
sqlctl connections list
sqlctl sessions list                        # 已打开的控制台
sqlctl tables prod                          # 列表
sqlctl schema prod users                    # 表结构（列 / 索引 / DDL）
sqlctl query prod -- SELECT id, name FROM users LIMIT 20
sqlctl query prod --json -- SELECT * FROM orders LIMIT 100
sqlctl query prod --check -- "DELETE FROM logs WHERE id=1"
sqlctl query prod --confirm-token T -- "DELETE FROM logs WHERE id=1"
sqlctl query prod --tx -- "UPDATE a SET x=1 WHERE id=1" "INSERT INTO log VALUES (1)"
sqlctl status 7
```

注意：探索性查询带 `LIMIT` 并用 `--json` / `--csv`；黑名单（无 WHERE 的 UPDATE/DELETE、DROP DATABASE 等）任何策略下都拦截（退出码 2）。

## redisctl — Redis / Valkey

```
redisctl connections list
redisctl sessions list
redisctl exec prod -- HGETALL user:1
redisctl exec prod --arg "HSET" --arg "user:1" --arg "有 空格 的值"
redisctl exec prod --check -- FLUSHDB
redisctl exec prod --confirm-token T -- FLUSHDB
redisctl scan prod "user:*"                 # 安全 SCAN，禁止用 KEYS
redisctl status 3
```

注意：`--` 后按空格分词，含空格参数用 `--arg`；MOVED 错误表示集群 key 在其他节点（v1 不支持集群路由）。

## 排错

- 启动失败 → 重新运行一次新版桌面程序刷新路径，或检查 `OPSBOX_APP`；显式地址失效时请检查 `--url` / `OPSBOX_URL`。
- 「不支持自动会话」→ 退出托盘里的旧版 opsbox，运行新版并在「AI CLI」面板覆盖升级，重启 Agent。
- 命令卡在 pending → 让用户在 opsbox 窗口的待批准面板处理；`sshctl status <ID>` 可继续等待。
