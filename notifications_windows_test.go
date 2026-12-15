package main

import (
	"context"
	"encoding/xml"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"opsbox/internal/api"
	"opsbox/internal/platform/opscheck"
)

func TestApprovalNotificationActions(t *testing.T) {
	for _, scenario := range []struct {
		name, action, expected string
	}{
		{"approve", "approve", "confirm approve changed"},
		{"cancel", "approve", "confirm"},
		{"reject", "reject", "reject changed"},
		{"view", "view", "focus"},
		{"unknown", "invalid", ""},
		{"expired", "approve", ""},
		{"disabled", "approve", ""},
		{"stale", "reject", "reject focus"},
		{"unreadable", "approve", "confirm focus"},
		{"test", "approve", "test:approve"},
		{"failed", "approve", ""},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			review := api.Approval{
				Pending:        opscheck.Pending{Module: "sql", ID: 7, ConnectionID: 3, CreatedAt: time.Now().UnixMilli()},
				Target:         api.SessionTarget{Module: "sql", ConnectionID: 3},
				ConnectionName: "示例<&>\x00\n\u202ename",
				Operation:      "SQL 写操作",
				Details:        "sensitive raw statement",
			}
			var calls []string
			var token string
			notifier := &approvalNotifier{
				enabled: func() bool { return scenario.name != "disabled" },
				push: func(payload string) error {
					var toast struct {
						Launch  string `xml:"launch,attr"`
						Actions []struct {
							Args string `xml:"arguments,attr"`
						} `xml:"actions>action"`
					}
					if err := xml.Unmarshal([]byte(payload), &toast); err != nil {
						t.Fatal(err)
					}
					if strings.Contains(payload, review.Details) || strings.Contains(payload, "\u202e") || !strings.Contains(payload, "示例&lt;&amp;&gt;") {
						t.Fatal("toast exposed command or incorrectly escaped alias")
					}
					token = strings.TrimPrefix(toast.Launch, "view:")
					if token == toast.Launch || len(token) < 20 || len(toast.Actions) != 3 {
						t.Fatalf("unexpected toast actions: %+v", toast)
					}
					for index, action := range []string{"view", "approve", "reject"} {
						if toast.Actions[index].Args != action+":"+token {
							t.Fatalf("incorrect %s callback", action)
						}
					}
					if scenario.name == "failed" {
						return errors.New("notifications unavailable")
					}
					return nil
				},
				focus: func(target api.SessionTarget) {
					if target != review.Target {
						t.Fatal("wrong connection")
					}
					calls = append(calls, "focus")
				},
				confirm: func(deadline context.Context, shown api.Approval) (bool, error) {
					calls = append(calls, "confirm")
					if shown != review {
						t.Fatal("incorrect review")
					}
					if scenario.name == "unreadable" {
						return false, errors.New("use desktop")
					}
					return scenario.name != "cancel", nil
				},
				decide: func(ctx context.Context, shown api.Approval, approve bool) error {
					if shown != review {
						t.Fatal("incorrect approval")
					}
					if approve {
						calls = append(calls, "approve")
					} else {
						calls = append(calls, "reject")
					}
					if scenario.name == "stale" {
						return api.ErrNotPending
					}
					return nil
				},
				changed: func(module string) { calls = append(calls, "changed") },
				tested:  func(action string) { calls = append(calls, "test:"+action) },
			}
			notice := approvalNotice{review: review, test: scenario.name == "test"}
			if err := notifier.send(notice); (err != nil) != (scenario.name == "failed") {
				t.Fatalf("send: %v", err)
			}
			if scenario.name == "expired" {
				notice.review.CreatedAt = time.Now().Add(-toastTTL).UnixMilli()
				notifier.notices.Store(token, notice)
			}
			notifier.activate(t.Context(), "approve:missing")
			notifier.activate(t.Context(), scenario.action+":"+token)
			notifier.activate(t.Context(), scenario.action+":"+token)
			if got := strings.Join(calls, " "); got != scenario.expected {
				t.Fatalf("got %q, want %q", got, scenario.expected)
			}
		})
	}
}

func TestSubmissionNotificationActions(test *testing.T) {
	for _, scenario := range []struct {
		name, action     string
		accepted, review bool
	}{
		{"submit", "submit", true, false},
		{"cancel", "cancel", false, false},
		{"view_cancel", "view", false, true},
		{"view_accept", "view", true, true},
		{"disabled", "submit", false, false},
		{"disconnected", "submit", false, false},
	} {
		test.Run(scenario.name, func(test *testing.T) {
			ctx, cancel := context.WithCancel(test.Context())
			defer cancel()
			prompt := &submissionPrompt{ctx: ctx, result: make(chan bool, 2)}
			var token string
			reviewed := false
			notifier := &approvalNotifier{
				enabled: func() bool { return scenario.name != "disabled" },
				confirm: func(ctx context.Context, review api.Approval) (bool, error) {
					reviewed = true
					return scenario.name == "view_accept", nil
				},
				push: func(payload string) error {
					var toast struct {
						Launch  string `xml:"launch,attr"`
						Actions []struct {
							Args string `xml:"arguments,attr"`
						} `xml:"actions>action"`
					}
					if err := xml.Unmarshal([]byte(payload), &toast); err != nil {
						test.Fatal(err)
					}
					token = strings.TrimPrefix(toast.Launch, "view:")
					if token == toast.Launch || len(toast.Actions) != 3 || toast.Actions[1].Args != "submit:"+token || toast.Actions[2].Args != "cancel:"+token || strings.Contains(payload, "secret") || strings.Contains(payload, "approve:") {
						test.Fatal("incorrect submission toast")
					}
					return nil
				},
			}
			review := api.Approval{Pending: opscheck.Pending{CreatedAt: time.Now().UnixMilli()}, Details: "secret"}
			if err := notifier.send(approvalNotice{review: review, submission: prompt}); err != nil {
				test.Fatal(err)
			}
			if scenario.name == "disconnected" {
				cancel()
			}
			notifier.activate(test.Context(), "approve:"+token)
			notifier.activate(test.Context(), scenario.action+":"+token)
			notifier.activate(test.Context(), "submit:"+token)
			if scenario.name == "disconnected" {
				if len(prompt.result) != 0 {
					test.Fatal("accepted after disconnect")
				}
				return
			}
			if len(prompt.result) != 1 || <-prompt.result != scenario.accepted || reviewed != scenario.review {
				test.Fatal("unexpected submission result")
			}
		})
	}
}

func TestApprovalNotificationSettings(t *testing.T) {
	app := NewApp()
	app.cfgPath = filepath.Join(t.TempDir(), "config.json")
	app.cfg.Secret = "test"
	app.testNotification = func() error { return nil }
	if !app.approvalNotificationsEnabled() {
		t.Fatal("notifications should default to enabled")
	}
	for _, enabled := range []bool{false, true} {
		if err := app.SetApprovalNotifications(enabled); err != nil {
			t.Fatal(err)
		}
		saved, err := loadConfig(app.cfgPath)
		if err != nil || saved.Secret != "test" || saved.DisableApprovalNotifications == enabled || app.approvalNotificationsEnabled() != enabled {
			t.Fatalf("settings not persisted: %v", err)
		}
	}
}
