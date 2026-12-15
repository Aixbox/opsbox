package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"html"
	"log/slog"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"

	"git.sr.ht/~jackmordaunt/go-toast/v2/wintoast"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"opsbox/internal/api"
	"opsbox/internal/platform/opscheck"
)

const (
	toastAppID = "opsbox"
	toastGUID  = "{EC7D3FAD-6A56-492D-B984-2961AF43307C}"
	toastTTL   = 5 * time.Minute
)

type approvalNotice struct {
	review     api.Approval
	test       bool
	submission *submissionPrompt
}

type submissionPrompt struct {
	ctx    context.Context
	result chan bool
}

type approvalNotifier struct {
	notices sync.Map
	push    func(string) error
	enabled func() bool
	confirm func(context.Context, api.Approval) (bool, error)
	tested  func(string)
	focus   func(api.SessionTarget)
	decide  func(context.Context, api.Approval, bool) error
	changed func(string)
}

func (app *App) reviewNotification(ctx context.Context, review api.Approval) bool {
	item := NotificationReview{Key: rand.Text(), Operation: review.Operation, Connection: review.ConnectionName, Details: review.Details, ID: review.ID}
	answer := make(chan bool, 1)
	stop := wailsruntime.EventsOnce(app.ctx, "opsbox:review:"+item.Key, func(args ...any) {
		answer <- len(args) == 1 && args[0] == true
	})
	defer stop()
	app.reviews.mu.Lock()
	app.reviews.items = append(app.reviews.items, item)
	app.reviews.mu.Unlock()
	app.showWindow(app.ctx)
	wailsruntime.EventsEmit(app.ctx, "opsbox:review")
	defer func() {
		app.reviews.mu.Lock()
		app.reviews.items = slices.DeleteFunc(app.reviews.items, func(entry NotificationReview) bool { return entry.Key == item.Key })
		app.reviews.mu.Unlock()
		wailsruntime.EventsEmit(app.ctx, "opsbox:review")
	}()
	select {
	case accepted := <-answer:
		return accepted && ctx.Err() == nil
	case <-ctx.Done():
		return false
	}
}

func (a *App) startApprovalNotifications(parent context.Context) {
	ctx, cancel := context.WithCancel(parent)
	a.stopNotifications = cancel
	notifier := &approvalNotifier{
		enabled: a.approvalNotificationsEnabled,
		confirm: func(deadline context.Context, review api.Approval) (bool, error) {
			if review.ID != 0 {
				latest, err := a.server.PendingApproval(deadline, review.Pending)
				if err != nil || latest != review {
					return false, api.ErrNotPending
				}
			}
			return a.reviewNotification(deadline, review), nil
		},
		focus:   a.focusSession,
		decide:  a.server.DecideApproval,
		changed: func(module string) { wailsruntime.EventsEmit(ctx, "opsbox:approval", module) },
		tested: func(action string) {
			label := map[string]string{"view": "查看详情", "approve": "批准", "reject": "拒绝"}[action]
			wailsruntime.EventsEmit(ctx, "opsbox:notification-test", label)
		},
		push: func(payload string) error {
			if err := wintoast.SetAppData(wintoast.AppData{AppID: toastAppID, GUID: toastGUID}); err != nil {
				return err
			}
			return wintoast.Push(toastAppID, payload)
		},
	}
	pending := make(chan opscheck.Pending, 32)
	type delivery struct {
		notice approvalNotice
		result chan error
	}
	requests := make(chan delivery)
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
	deliver := func(parent context.Context, notice approvalNotice) error {
		deadline, stop := context.WithTimeout(parent, 5*time.Second)
		defer stop()
		result := make(chan error, 1)
		select {
		case requests <- delivery{notice: notice, result: result}:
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
	a.testNotification = func() error {
		return deliver(ctx, approvalNotice{test: true, review: api.Approval{
			Pending: opscheck.Pending{CreatedAt: time.Now().UnixMilli()}, ConnectionName: "本地演示（不连接服务器）",
		}})
	}
	a.server.SetSubmissionHandler(func(request context.Context, review api.Approval) (bool, error) {
		if !notifier.enabled() {
			return false, errors.New("已关闭 Windows 审批通知")
		}
		deadline, stop := context.WithDeadline(request, time.UnixMilli(review.CreatedAt).Add(toastTTL))
		defer stop()
		prompt := &submissionPrompt{ctx: deadline, result: make(chan bool, 1)}
		if err := deliver(deadline, approvalNotice{review: review, submission: prompt}); err != nil {
			return false, err
		}
		select {
		case confirmed := <-prompt.result:
			return confirmed && notifier.enabled() && deadline.Err() == nil && ctx.Err() == nil, nil
		case <-deadline.Done():
		case <-ctx.Done():
		}
		return false, nil
	})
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
			case request := <-requests:
				request.result <- notifier.send(request.notice)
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
	if err := notifier.push(approvalXML(notice, token)); err != nil {
		notifier.notices.Delete(token)
		return err
	}
	if notice.submission != nil {
		context.AfterFunc(notice.submission.ctx, func() { notifier.notices.Delete(token) })
	} else {
		time.AfterFunc(notice.remaining(), func() { notifier.notices.Delete(token) })
	}
	return nil
}

func approvalXML(notice approvalNotice, token string) string {
	review := notice.review
	title := fmt.Sprintf("%s #%d 待批准", review.Operation, review.ID)
	description := "批准前会在 opsbox 内核对详情。按钮 5 分钟内有效。"
	positive, negative, accept, decline := "批准…", "拒绝", "approve", "reject"
	if notice.submission != nil {
		title = review.Operation + " · 确认提交"
		description = "仅送交审批，批准后才会执行。点击正文核对详情。"
		positive, negative, accept, decline = "送交审批", "取消", "submit", "cancel"
	} else if notice.test {
		title = "审批通知测试"
		description = "仅测试按钮，结果显示在应用设置中。"
		positive = "批准"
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
	return fmt.Sprintf(`<toast activationType="foreground" duration="long" launch="view:%[1]s">
<visual><binding template="ToastGeneric">
<text>%[2]s</text>
<text>连接：%[3]s</text>
<text>%[4]s</text>
</binding></visual>
<actions>
<action activationType="foreground" content="查看详情" arguments="view:%[1]s"/>
<action activationType="foreground" content="%[5]s" arguments="%[7]s:%[1]s"/>
<action activationType="foreground" content="%[6]s" arguments="%[8]s:%[1]s"/>
</actions></toast>`, token, html.EscapeString(title), html.EscapeString(string(name)), description, positive, negative, accept, decline)
}

func (notifier *approvalNotifier) activate(ctx context.Context, args string) {
	action, token, ok := strings.Cut(args, ":")
	if !ok {
		return
	}
	value, ok := notifier.notices.Load(token)
	if !ok {
		return
	}
	notice := value.(approvalNotice)
	if notice.submission != nil {
		if action != "view" && action != "submit" && action != "cancel" {
			return
		}
	} else if action != "view" && action != "approve" && action != "reject" {
		return
	}
	if _, ok := notifier.notices.LoadAndDelete(token); !ok || ctx.Err() != nil || notice.remaining() <= 0 {
		return
	}
	if notice.test {
		notifier.tested(action)
		return
	}
	review := notice.review
	if prompt := notice.submission; prompt != nil {
		if prompt.ctx.Err() != nil {
			return
		}
		confirmed := action == "submit"
		if action == "view" && notifier.enabled() {
			accepted, err := notifier.confirm(prompt.ctx, review)
			confirmed = accepted && err == nil
		}
		prompt.result <- confirmed && notifier.enabled() && prompt.ctx.Err() == nil && ctx.Err() == nil && notice.remaining() > 0
		return
	}
	if !notifier.enabled() {
		return
	}
	if action == "approve" {
		deadline, cancel := context.WithTimeout(ctx, notice.remaining())
		defer cancel()
		confirmed, err := notifier.confirm(deadline, review)
		if err != nil {
			notifier.focus(review.Target)
			return
		}
		if !confirmed || deadline.Err() != nil {
			return
		}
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
