package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"html"
	"log/slog"
	"runtime"
	"strings"
	"sync"
	"time"
	"unicode"

	"git.sr.ht/~jackmordaunt/go-toast/v2/wintoast"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/sys/windows"

	"opsbox/internal/api"
	"opsbox/internal/platform/opscheck"
)

const (
	toastAppID = "opsbox"
	toastGUID  = "{EC7D3FAD-6A56-492D-B984-2961AF43307C}"
	toastTTL   = 5 * time.Minute
)

type approvalNotice struct {
	review api.Approval
	test   bool
}

type approvalNotifier struct {
	notices sync.Map
	push    func(string) error
	enabled func() bool
	confirm func(api.Approval) (bool, error)
	tested  func(string)
	focus   func(api.SessionTarget)
	decide  func(context.Context, api.Approval, bool) error
	changed func(string)
}

func (a *App) startApprovalNotifications(parent context.Context) {
	ctx, cancel := context.WithCancel(parent)
	a.stopNotifications = cancel
	notifier := &approvalNotifier{
		enabled: a.approvalNotificationsEnabled,
		confirm: func(review api.Approval) (bool, error) {
			if review.ID != 0 {
				latest, err := a.server.PendingApproval(ctx, review.Pending)
				if err != nil || latest != review {
					return false, api.ErrNotPending
				}
			}
			return confirmApproval(review)
		},
		focus:   a.focusSession,
		decide:  a.server.DecideApproval,
		changed: func(module string) { wailsruntime.EventsEmit(ctx, "opsbox:approval", module) },
		tested: func(action string) {
			label := map[string]string{"view": "查看详情", "approve": "批准", "reject": "拒绝"}[action]
			_, _ = notificationDialog("测试通知：已选择「"+label+"」。没有连接服务器或执行操作。", windows.MB_OK|windows.MB_ICONINFORMATION)
		},
		push: func(payload string) error {
			if err := wintoast.SetAppData(wintoast.AppData{AppID: toastAppID, GUID: toastGUID}); err != nil {
				return err
			}
			return wintoast.Push(toastAppID, payload)
		},
	}
	pending := make(chan opscheck.Pending, 32)
	tests := make(chan chan error)
	a.server.SetPendingHandler(func(request opscheck.Pending) {
		notifier.changed(request.Module)
		if !notifier.enabled() {
			return
		}
		select {
		case pending <- request:
		default:
			slog.Warn("approval notification queue full", "module", request.Module, "id", request.ID)
		}
	})
	a.testNotification = func() error {
		deadline, stop := context.WithTimeout(ctx, 5*time.Second)
		defer stop()
		result := make(chan error, 1)
		select {
		case tests <- result:
		case <-deadline.Done():
			return deadline.Err()
		}
		select {
		case err := <-result:
			return err
		case <-deadline.Done():
			return deadline.Err()
		}
	}
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		wintoast.SetActivationCallback(func(appID, args string, _ []wintoast.UserData) {
			if appID == toastAppID && ctx.Err() == nil {
				go notifier.activate(ctx, args)
			}
		})
		for {
			select {
			case <-ctx.Done():
				return
			case result := <-tests:
				result <- notifier.send(approvalNotice{test: true, review: api.Approval{
					Pending:        opscheck.Pending{CreatedAt: time.Now().UnixMilli()},
					Operation:      "测试审批",
					ConnectionName: "本地演示（不连接服务器）",
					Details:        "仅测试通知按钮，不会提交或执行任何操作。",
				}})
			case request := <-pending:
				if !notifier.enabled() {
					continue
				}
				review, err := a.server.PendingApproval(ctx, request)
				if err == nil {
					err = notifier.send(approvalNotice{review: review})
				}
				if err != nil && !errors.Is(err, api.ErrNotPending) {
					slog.Warn("send approval notification", "module", request.Module, "id", request.ID, "error", err)
				}
			}
		}
	}()
}

func (notice approvalNotice) remaining() time.Duration {
	return time.Until(time.UnixMilli(notice.review.CreatedAt).Add(toastTTL))
}

func (notifier *approvalNotifier) send(notice approvalNotice) error {
	if notice.remaining() <= 0 {
		return api.ErrNotPending
	}
	token := rand.Text()
	notifier.notices.Store(token, notice)
	if err := notifier.push(approvalXML(notice.review, token)); err != nil {
		notifier.notices.Delete(token)
		return err
	}
	time.AfterFunc(notice.remaining(), func() { notifier.notices.Delete(token) })
	return nil
}

func approvalXML(review api.Approval, token string) string {
	title := fmt.Sprintf("%s #%d 待批准", review.Operation, review.ID)
	if review.ID == 0 {
		title = "审批通知测试"
	}
	name := []rune(strings.Map(func(char rune) rune {
		if !unicode.IsPrint(char) {
			return ' '
		}
		return char
	}, review.ConnectionName))
	if len(name) > 36 {
		name = append(name[:36], '…')
	}
	return fmt.Sprintf(`<toast activationType="foreground" launch="view:%[1]s">
<visual><binding template="ToastGeneric">
<text>%[2]s</text>
<text>连接：%[3]s</text>
<text>批准前会显示操作详情。按钮 5 分钟内有效。</text>
</binding></visual>
<actions>
<action activationType="foreground" content="查看详情" arguments="view:%[1]s"/>
<action activationType="foreground" content="批准…" arguments="approve:%[1]s"/>
<action activationType="foreground" content="拒绝" arguments="reject:%[1]s"/>
</actions></toast>`, token, html.EscapeString(title), html.EscapeString(string(name)))
}

func (notifier *approvalNotifier) activate(ctx context.Context, args string) {
	action, token, ok := strings.Cut(args, ":")
	if !ok || (action != "view" && action != "approve" && action != "reject") {
		return
	}
	value, ok := notifier.notices.LoadAndDelete(token)
	if !ok {
		return
	}
	notice := value.(approvalNotice)
	if ctx.Err() != nil || notice.remaining() <= 0 || (!notice.test && !notifier.enabled()) {
		return
	}
	review := notice.review
	if action == "approve" {
		confirmed, err := notifier.confirm(review)
		if err != nil && !notice.test {
			notifier.focus(review.Target)
			return
		}
		if !confirmed || err != nil {
			return
		}
	}
	if notice.test {
		notifier.tested(action)
		return
	}
	if ctx.Err() != nil || !notifier.enabled() {
		return
	}
	if action == "view" || notice.remaining() <= 0 {
		notifier.focus(review.Target)
		return
	}
	if err := notifier.decide(ctx, review, action == "approve"); err != nil {
		slog.Warn("approval no longer available", "module", review.Module, "id", review.ID)
		notifier.focus(review.Target)
		return
	}
	notifier.changed(review.Module)
}

func confirmApproval(review api.Approval) (bool, error) {
	if len([]rune(review.Details)) > 320 || strings.IndexFunc(review.ConnectionName+review.Details, func(char rune) bool {
		return !unicode.IsPrint(char)
	}) >= 0 {
		return false, errors.New("请在应用内查看完整操作")
	}
	message := fmt.Sprintf("%s #%d\n连接：%s\n\n%s\n\n确定批准此操作？取消将保留待批状态。", review.Operation, review.ID, review.ConnectionName, review.Details)
	answer, err := notificationDialog(message, windows.MB_OKCANCEL|windows.MB_DEFBUTTON2|windows.MB_ICONWARNING)
	const idOK = 1
	return answer == idOK, err
}

func notificationDialog(message string, flags uint32) (int32, error) {
	text, err := windows.UTF16PtrFromString(message)
	if err != nil {
		return 0, err
	}
	caption, _ := windows.UTF16PtrFromString("opsbox · 审批")
	return windows.MessageBox(0, text, caption, flags|windows.MB_SETFOREGROUND)
}
