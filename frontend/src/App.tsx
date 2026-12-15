import { Tabs } from "@heroui/react";
import { Button } from "@heroui/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Plus, Settings2 } from "lucide-react";
import { useContext, useEffect, useState, type ReactNode } from "react";
import { SessionFocus, useSessionDrawer } from "~/features/session-focus";
import { desktopApi, type SessionTarget } from "~/lib/api/desktop";
import { AppSettingsDialog } from "~/features/app-settings-dialog";
import { NotificationReviewDialog } from "~/features/notification-review";
import { CliDialog } from "~/features/cli-dialog";
import { TitleBar } from "~/features/title-bar";
import SshLogsPage from "~/features/ssh-logs-page";
import SqlLogsPage from "~/features/sql-logs-page";
import RedisLogsPage from "~/features/redis-logs-page";
import SqlPage from "~/features/sql-page";
import RedisPage from "~/features/redis-page";
import {
  ConfirmDialog,
  DataTable,
  PageHeader,
  QueryError,
  RefreshButton,
  RowTestButton,
  StatusChip,
  AgentPrompt,
  dateTime,
  type Confirmation,
} from "~/features/shared";
import { useSshActions } from "~/features/ssh/actions";
import { ConnectionDrawer } from "~/features/ssh/connection-form";
import { ExecDialog } from "~/features/ssh/exec-dialog";
import { PendingPanel } from "~/features/ssh/pending-panel";
import { SettingsDialog } from "~/features/ssh/settings-dialog";
import { PolicyChip, sshKey } from "~/features/ssh/shared";
import { TerminalDrawer } from "~/features/ssh/terminal-drawer";
import { sshApi, type SshConnection } from "~/lib/api/ssh";

function SshPage() {
  const connections = useQuery({
    queryKey: [...sshKey, "connections"],
    queryFn: ({ signal }) => sshApi.connections(signal),
    refetchInterval: 15_000,
  });
  const pending = useQuery({
    queryKey: [...sshKey, "pending"],
    queryFn: ({ signal }) => sshApi.pending(signal),
    refetchInterval: 5_000,
  });
  const settings = useQuery({
    queryKey: [...sshKey, "settings"],
    queryFn: ({ signal }) => sshApi.settings(signal),
  });
  const actions = useSshActions();
  const [editor, setEditor] = useState<SshConnection | "new" | null>(null);
  const { connection: terminal, focus, open: setTerminal } = useSessionDrawer("ssh", connections.data?.items);
  const [exec, setExec] = useState<SshConnection | null>(null);
  const [showSettings, setShowSettings] = useState(false);
  const [confirmation, setConfirmation] = useState<Confirmation | null>(null);
  const pendingCount = pending.data?.items.length ?? 0;

  function rowAction(row: SshConnection, key: string) {
    switch (key) {
      case "terminal":
        setTerminal(row);
        break;
      case "exec":
        setExec(row);
        break;
      case "edit":
        setEditor(row);
        break;
      case "delete":
        setConfirmation({
          title: `删除连接 ${row.name}`,
          description: "相关执行日志会一并删除，进行中的会话会断开。",
          danger: true,
          label: "删除",
          action: () => actions.run(() => sshApi.deleteConnection(row.id), "连接已删除"),
        });
        break;
    }
  }

  return (
    <div className="min-w-0 space-y-6">
      <PageHeader
        title="SSH 管理"
        description="本地托管的 SSH 运维工具：凭证加密落盘，AI 通过本机 CLI 执行命令、传输文件；每条操作落审计，可按连接切换审批策略。"
      >
        <RefreshButton
          pending={connections.isFetching}
          onPress={() => {
            void connections.refetch();
            void pending.refetch();
          }}
        />
        <Button variant="secondary" isDisabled={!settings.data} onPress={() => setShowSettings(true)}>
          <Settings2 size={16} aria-hidden="true" />
          设置
        </Button>
        <Button onPress={() => setEditor("new")}>
          <Plus size={16} aria-hidden="true" />
          添加连接
        </Button>
      </PageHeader>
      {actions.feedback}
      <QueryError
        error={connections.error}
        retry={() => {
          void connections.refetch();
        }}
      />
      {pendingCount > 0 && (
        <PendingPanel
          items={pending.data?.items ?? []}
          onChanged={async () => {
            await pending.refetch();
            await actions.refresh();
          }}
        />
      )}
      <DataTable
        label="SSH 连接"
        rows={connections.data?.items ?? []}
        loading={connections.isPending}
        failed={connections.isError}
        empty="还没有连接。添加一台服务器后，即可在网页终端操作它；本机 CLI 落地后 AI 也能直接使用。"
        columns={[
          {
            key: "name",
            label: "连接",
            render: (row) => (
              <div className="min-w-0">
                <p className="font-medium">{row.name}</p>
                <p className="mt-1 truncate text-xs text-muted">
                  {row.username}@{row.host}:{row.port} · {row.authType === "key" ? "私钥" : "密码"}
                </p>
                {row.remark && <p className="mt-1 line-clamp-1 text-xs text-muted">{row.remark}</p>}
              </div>
            ),
          },
          { key: "policy", label: "策略", render: (row) => <PolicyChip policy={row.execPolicy} /> },
          {
            key: "status",
            label: "状态",
            render: (row) => <StatusChip status={row.enabled ? "active" : "disabled"} />,
          },
          {
            key: "hostKey",
            label: "主机指纹",
            render: (row) => (
              <span className="font-mono text-xs text-muted" title={row.hostKey || undefined}>
                {row.hostKey ? `${row.hostKey.slice(0, 20)}…` : "未记录（首连时记录）"}
              </span>
            ),
          },
          {
            key: "updated",
            label: "更新时间",
            render: (row) => <span className="text-sm">{dateTime(row.updatedAt)}</span>,
          },
          {
            key: "actions",
            label: "操作",
            render: (row) => (
              <div className="flex flex-wrap items-center gap-1">
                <Button
                  size="sm"
                  variant="tertiary"
                  isDisabled={!row.enabled}
                  onPress={() => setTerminal(row)}
                >
                  终端
                </Button>
                <Button
                  size="sm"
                  variant="tertiary"
                  isDisabled={!row.enabled}
                  onPress={() => rowAction(row, "exec")}
                >
                  执行命令
                </Button>
                <RowTestButton
                  run={actions.run}
                  action={() => sshApi.testConnection(row.id)}
                  successMessage={`${row.name} 连接成功，主机指纹已记录`}
                />
                <Button size="sm" variant="tertiary" onPress={() => rowAction(row, "edit")}>
                  编辑
                </Button>
                <Button size="sm" variant="tertiary" onPress={() => rowAction(row, "delete")}>
                  删除
                </Button>
              </div>
            ),
          },
        ]}
      />
      <section className="rounded-2xl border border-separator bg-surface-secondary p-4 text-sm leading-6 text-muted">
        <p className="font-medium text-foreground">使用说明（人 + AI Agent 协作）</p>
        <ol className="mt-1 list-decimal space-y-2 pl-5">
          <li>
            在上方「添加连接」配置服务器（密码或私钥均以 AES-256-GCM 加密保存在本机数据库，不会明文落盘，也永不下发给 AI Agent）；
          </li>
          <li>
            CLI 自动打开或复用已启用连接的终端。逐条审批策略下，新建终端和执行命令分别需要批准；
          </li>
          <li>
            右上角「AI CLI」一键安装命令行工具（装完重开终端），让 AI Agent（Claude Code 等）通过 sshctl 操控服务器，如：
            sshctl exec 连接名 -- df -h；完整用法与审批协议见仓库内 docs/cli.md；
          </li>
          <li>
            需审批的命令经你确认提交后，在「待批准操作」或 Windows 通知中批准才会执行。新建终端和文件传输也会按策略单独提醒；
          </li>
          <li>每条命令（含 Agent 发起的）都会在「日志」页留痕，输出加密存储、按天保留。</li>
        </ol>
        {pendingCount > 0 && <p className="mt-2 text-xs">待批准操作：{pendingCount} 条</p>}
        <AgentPrompt tool="sshctl" operation="exec" />
      </section>
      {editor && (
        <ConnectionDrawer
          connection={editor === "new" ? undefined : editor}
          onClose={() => setEditor(null)}
          onSaved={() => actions.refresh()}
        />
      )}
      {terminal && <TerminalDrawer key={terminal.id} connection={terminal} focus={focus} onClose={() => setTerminal(null)} />}
      {exec && <ExecDialog connection={exec} onClose={() => setExec(null)} />}
      {showSettings && settings.data && (
        <SettingsDialog
          settings={settings.data}
          onClose={() => setShowSettings(false)}
          onSaved={() => actions.refresh()}
        />
      )}
      <ConfirmDialog confirmation={confirmation} onClose={() => setConfirmation(null)} />
    </div>
  );
}

// 模块内二级视图：连接管理 / 执行日志。
// .tabs--sub 为 styles.css 里的紧凑款标签（比主导航小一号、不撑满整行），
// 明确「连接/日志」是模块内二级切换，与顶部 SSH/数据库/Redis 主导航拉开层级。
function ModulePanel({ label, main, logs }: { label: string; main: ReactNode; logs: ReactNode }) {
  const [view, setView] = useState("main");
  const { target } = useContext(SessionFocus);
  useEffect(() => {
    if (target) setView("main");
  }, [target]);
  return (
    <Tabs selectedKey={view} onSelectionChange={(key) => setView(String(key))} className="tabs--sub">
      <Tabs.ListContainer>
        <Tabs.List aria-label={`${label}视图`}>
          <Tabs.Tab id="main" className="whitespace-nowrap">
            连接
            <Tabs.Indicator />
          </Tabs.Tab>
          <Tabs.Tab id="logs" className="whitespace-nowrap">
            日志
            <Tabs.Indicator />
          </Tabs.Tab>
        </Tabs.List>
      </Tabs.ListContainer>
      <Tabs.Panel id="main" className="pt-5">
        {main}
      </Tabs.Panel>
      <Tabs.Panel id="logs" className="pt-5">
        {logs}
      </Tabs.Panel>
    </Tabs>
  );
}

// opsbox 运维工具箱：SSH / 数据库 / Redis 三个模块共用一个本地服务，Tabs 切换；
// 顶部为自定义标题栏（拖拽 / 最小化 / 最大化 / 关闭 + 「AI CLI」「设置」入口），
// 无边框窗口下标题栏通栏置顶，内容区独立滚动。
export default function App() {
  const queryClient = useQueryClient();
  const [target, setTarget] = useState<SessionTarget | null>(null);
  const [tab, setTab] = useState("ssh");
  const [showCli, setShowCli] = useState(false);
  const [showSettings, setShowSettings] = useState(false);
  useEffect(() => {
    return desktopApi.watchApprovals((module) => {
      for (const key of ["pending", "logs"]) {
        void queryClient.invalidateQueries({ queryKey: [module, key] });
      }
    });
  }, [queryClient]);
  useEffect(() => {
    return desktopApi.watchSession((next) => {
      setShowCli(false);
      setShowSettings(false);
      setTab(next.module);
      setTarget(next);
      for (const key of ["connections", "sessions", "pending"]) {
        void queryClient.invalidateQueries({ queryKey: [next.module, key] });
      }
    });
  }, [queryClient]);
  return (
    <div className="flex h-screen flex-col overflow-hidden">
      <TitleBar onOpenSettings={() => setShowSettings(true)} onOpenCli={() => setShowCli(true)} />
      <main className="min-h-0 flex-1 overflow-y-auto">
        <SessionFocus.Provider value={{ target, dismiss: () => setTarget(null) }}>
          <Tabs
            className="mx-auto max-w-6xl px-6 py-8"
            selectedKey={tab}
            onSelectionChange={(key) => {
              setTarget(null);
              setTab(String(key));
            }}
          >
            <Tabs.ListContainer>
              <Tabs.List aria-label="运维模块">
                <Tabs.Tab id="ssh" className="whitespace-nowrap">
                  SSH
                  <Tabs.Indicator />
                </Tabs.Tab>
                <Tabs.Tab id="sql" className="whitespace-nowrap">
                  数据库
                  <Tabs.Indicator />
                </Tabs.Tab>
                <Tabs.Tab id="redis" className="whitespace-nowrap">
                  Redis
                  <Tabs.Indicator />
                </Tabs.Tab>
              </Tabs.List>
            </Tabs.ListContainer>
            <Tabs.Panel id="ssh" className="pt-5">
              <ModulePanel label="SSH" main={<SshPage />} logs={<SshLogsPage />} />
            </Tabs.Panel>
            <Tabs.Panel id="sql" className="pt-5">
              <ModulePanel label="数据库" main={<SqlPage />} logs={<SqlLogsPage />} />
            </Tabs.Panel>
            <Tabs.Panel id="redis" className="pt-5">
              <ModulePanel label="Redis" main={<RedisPage />} logs={<RedisLogsPage />} />
            </Tabs.Panel>
          </Tabs>
        </SessionFocus.Provider>
      </main>
      {showCli && <CliDialog onClose={() => setShowCli(false)} />}
      {showSettings && <AppSettingsDialog onClose={() => setShowSettings(false)} />}
      <NotificationReviewDialog />
    </div>
  );
}
