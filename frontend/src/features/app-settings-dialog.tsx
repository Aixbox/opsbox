import { Button } from "@heroui/react";
import { useEffect, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Choice, Toggle } from "~/features/fields";
import { FormDialog, Notice, errorMessage } from "~/features/shared";
import { desktopApi, type AppSettings } from "~/lib/api/desktop";

const appSettingsKey = ["desktop", "app-settings"] as const;

/**
 * 应用设置：点 X 关窗行为（托盘 / 退出）与开机自启。
 * 由 Wails 绑定提供，保存即时生效；自启与托盘菜单是同一个注册表开关。
 */
export function AppSettingsDialog({ onClose }: { onClose: () => void }) {
  const queryClient = useQueryClient();
  const settings = useQuery({ queryKey: appSettingsKey, queryFn: () => desktopApi.appSettings() });
  const [closeAction, setCloseAction] = useState<AppSettings["closeAction"]>("tray");
  const [autostart, setAutostart] = useState(false);
  const [notifications, setNotifications] = useState(true);
  const [tested, setTested] = useState("");
  const test = useMutation({ mutationFn: () => desktopApi.testApprovalNotification(), onMutate: () => setTested("") });
  useEffect(() => desktopApi.watchNotificationTest(setTested), []);

  useEffect(() => {
    if (settings.data) {
      setCloseAction(settings.data.closeAction);
      setAutostart(settings.data.autostart);
      setNotifications(settings.data.approvalNotifications ?? false);
    }
  }, [settings.data]);

  const save = useMutation({
    mutationFn: async () => {
      const current = settings.data;
      if (!current) return;
      // 只提交变化项：关窗行为写 config.json，自启写注册表（同时刷新托盘菜单）。
      if (current.closeAction !== closeAction) {
        await desktopApi.setCloseAction(closeAction);
      }
      if (current.autostart !== autostart) {
        await desktopApi.setAutostart(autostart);
      }
      if (current.approvalNotifications !== undefined && current.approvalNotifications !== notifications) {
        await desktopApi.setApprovalNotifications(notifications);
      }
    },
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: appSettingsKey });
      onClose();
    },
  });

  return (
    <FormDialog
      title="应用设置"
      description="设置保存后立即生效。开机自启与托盘菜单中的开关同步。"
      onClose={onClose}
      onSubmit={() => save.mutateAsync()}
      dialogClassName="w-full sm:max-w-lg"
      submitDisabled={!settings.data || save.isPending}
    >
      {settings.isPending && <p className="text-sm text-muted">读取设置…</p>}
      {settings.isError && (
        <Notice status="danger" title="设置读取失败">
          {errorMessage(settings.error)}
        </Notice>
      )}
      {settings.data && (
        <>
          <Choice
            label="关闭窗口（点 X）时"
            value={closeAction}
            onChange={(value) => setCloseAction(value === "exit" ? "exit" : "tray")}
            options={[
              { value: "tray", label: "最小化到系统托盘（推荐）" },
              { value: "exit", label: "退出应用" },
            ]}
            description="最小化到托盘时本地服务保持运行，托盘单击可唤回窗口；退出则停止服务。下次 CLI 调用可自动启动应用。"
          />
          <Toggle
            label="开机自启"
            selected={autostart}
            onChange={setAutostart}
            description="登录 Windows 后自动在后台运行 opsbox（写入当前用户注册表 Run 项，不弹窗口时驻留托盘）。"
          />
          {settings.data.approvalNotifications !== undefined && (
            <div className="space-y-2">
              <Toggle
                label="Windows 审批通知"
                selected={notifications}
                onChange={setNotifications}
                description="在 Windows 右下角显示连接名和操作类型，隐藏命令原文。可以直接拒绝，或点「批准…」在 opsbox 内核对详情。"
              />
              <div className="flex items-center gap-2">
                <Button type="button" size="sm" variant="secondary" isDisabled={test.isPending} onPress={() => test.mutate()}>
                  发送测试通知
                </Button>
                <span className="text-xs text-muted" role="status">
                  {tested ? `已收到「${tested}」，未执行任何操作。` : test.isSuccess ? "已发送。若未看到右下角横幅，请检查系统通知和勿扰设置。" : "仅测试按钮，不连接服务器。"}
                </span>
              </div>
              {test.isError && <Notice status="danger" title="测试通知发送失败">{errorMessage(test.error)}</Notice>}
            </div>
          )}
        </>
      )}
      {save.isError && (
        <Notice status="danger" title="保存失败">
          {errorMessage(save.error)}
        </Notice>
      )}
    </FormDialog>
  );
}
