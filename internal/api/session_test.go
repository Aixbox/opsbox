package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"opsbox/internal/cliapp"
	"opsbox/internal/platform/opscheck"
	"opsbox/internal/platform/security"
	"opsbox/internal/platform/sshx/sshtest"
	"opsbox/internal/ssh"
	"opsbox/internal/store"
)

func sessionServer(t *testing.T) (*Server, *cliapp.Client, chan SessionTarget) {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	cipher, err := security.NewTokenCipher("test-secret")
	if err != nil {
		t.Fatal(err)
	}
	server, err := New(db, cipher, nil, "test")
	if err != nil {
		t.Fatal(err)
	}
	focus := make(chan SessionTarget, 12)
	server.SetShowSession(func(target SessionTarget) { focus <- target })
	host := httptest.NewServer(server.engine)
	t.Cleanup(host.Close)
	return server, &cliapp.Client{BaseURL: host.URL, HTTP: host.Client()}, focus
}

func TestConsoleFocusAndApproval(t *testing.T) {
	server, client, focus := sessionServer(t)
	pending := make(chan opscheck.Pending, 8)
	server.SetPendingHandler(func(request opscheck.Pending) { pending <- request })
	prompts := make(chan Approval, 4)
	server.SetSubmissionHandler(func(ctx context.Context, review Approval) (bool, error) {
		prompts <- review
		return true, nil
	})
	ctx := t.Context()
	for _, item := range []struct {
		module, operation, logs, payload, write string
	}{
		{"sql", "query", "queries", `{"name":"local","engine":"mysql","host":"127.0.0.1","port":1,"username":"demo","password":"test","database":"app","writePolicy":"confirm"}`, `{"sql":"INSERT INTO demo VALUES (1)"}`},
		{"redis", "exec", "commands", `{"name":"local","host":"127.0.0.1","port":1,"db":0,"writePolicy":"confirm"}`, `{"args":["SET","demo","1"]}`},
	} {
		t.Run(item.module, func(t *testing.T) {
			path := "/api/v1/" + item.module + "/connections"
			var conn struct{ ID int64 }
			if _, err := client.Do(ctx, http.MethodPost, path, json.RawMessage(item.payload), &conn); err != nil {
				t.Fatal(err)
			}
			operation := fmt.Sprintf("%s/%d/%s", path, conn.ID, item.operation)
			var check cliapp.CheckOutcome
			if _, err := client.Do(ctx, http.MethodPost, operation+"/check", json.RawMessage(item.write), &check); err != nil || check.Action != "approval" || len(focus) != 0 || !strings.Contains(check.Guidance, "触发交互式选择框（Ask User / User Input）") {
				t.Fatalf("check: %+v %v", check, err)
			}
			first, err := client.FocusSession(ctx, item.module, conn.ID, "", 0, io.Discard)
			if err != nil || first == "" {
				t.Fatalf("first session: %s %v", first, err)
			}
			next, err := client.FocusSession(ctx, item.module, conn.ID, "", 0, io.Discard)
			if err != nil || first != next || len(focus) != 2 || (<-focus).SessionID != first || (<-focus).SessionID != next {
				t.Fatalf("reuse: %s %v", next, err)
			}
			if _, err := client.FocusSession(ctx, item.module, conn.ID, "missing", 0, io.Discard); err == nil || len(focus) != 0 {
				t.Fatal("unexpected fallback for missing session")
			}
			_, err = client.Do(ctx, http.MethodPost, operation, json.RawMessage(item.write), nil)
			if !cliapp.IsCheckRequired(err) || len(pending) != 0 {
				t.Fatalf("missing precheck: %v", err)
			}
			var body map[string]any
			if err := json.Unmarshal([]byte(item.write), &body); err != nil {
				t.Fatal(err)
			}
			if err := client.AskWindows(ctx, item.module, conn.ID, time.Second, body, io.Discard); err != nil {
				t.Fatal(err)
			}
			if len(prompts) != 1 || len(pending) != 0 || body["confirmToken"] != check.Token || body["requireApproval"] != true {
				t.Fatal("confirmation must only authorize submission")
			}
			preview := <-prompts
			if preview.Module != item.module || preview.ConnectionID != conn.ID || preview.ConnectionName != "local" || !strings.Contains(preview.Details, "demo") {
				t.Fatalf("incorrect preview: %+v", preview)
			}
			var result struct {
				ID     int64
				Status string
			}
			if _, err := client.Do(ctx, http.MethodPost, operation, body, &result); err != nil || result.Status != "pending" {
				t.Fatalf("confirmed: %+v %v", result, err)
			}
			for _, action := range []string{"approve", "reject"} {
				url := fmt.Sprintf("/api/v1/%s/%s/%d/%s", item.module, item.logs, result.ID, action)
				if status, _ := client.Do(ctx, http.MethodPost, url, nil, nil); status != http.StatusForbidden {
					t.Fatalf("CLI %s returned %d", action, status)
				}
			}
			if len(pending) != 1 {
				t.Fatalf("pending events: %d", len(pending))
			}
			request := <-pending
			review, err := server.PendingApproval(ctx, request)
			if err != nil || request.Module != item.module || request.ID != result.ID || review.Target.ConnectionID != conn.ID || review.ConnectionName != "local" || !strings.Contains(review.Details, "demo") {
				t.Fatalf("review: %+v %v", review, err)
			}
			stale := review
			stale.CreatedAt--
			if err := server.DecideApproval(ctx, stale, false); !errors.Is(err, ErrNotPending) {
				t.Fatalf("accepted a stale request: %v", err)
			}
			changed := review
			changed.Details = "different"
			if err := server.DecideApproval(ctx, changed, false); !errors.Is(err, ErrNotPending) {
				t.Fatalf("accepted changed details: %v", err)
			}
			if err := server.DecideApproval(ctx, review, false); err != nil {
				t.Fatal(err)
			}
			if err := server.DecideApproval(ctx, review, true); !errors.Is(err, ErrNotPending) || len(pending) != 0 {
				t.Fatalf("replayed rejected request: %v", err)
			}
		})
	}
}

func TestSSHAutoSession(t *testing.T) {
	remote, err := sshtest.Start("demo", "test")
	if err != nil {
		t.Fatal(err)
	}
	defer remote.Close()
	server, client, focus := sessionServer(t)
	pending := make(chan opscheck.Pending, 8)
	server.SetPendingHandler(func(request opscheck.Pending) { pending <- request })
	prompts := make(chan Approval, 2)
	server.SetSubmissionHandler(func(ctx context.Context, review Approval) (bool, error) {
		prompts <- review
		return false, nil
	})
	ctx := t.Context()
	input := ssh.ConnectionInput{Name: "demo", Host: "127.0.0.1", Port: remote.Port, Username: remote.User, AuthType: "password", Password: &remote.Password, ExecPolicy: "approve"}
	conn, err := server.sshService.CreateConnection(ctx, 1, input)
	if err != nil {
		t.Fatal(err)
	}
	body := map[string]any{"command": "echo demo"}
	if err := client.AskWindows(ctx, "ssh", conn.ID, time.Second, body, io.Discard); err == nil || len(prompts) != 1 || (<-prompts).Details != "echo demo" || body["confirmToken"] != nil || len(focus) != 0 || len(pending) != 0 || len(remote.Commands()) != 0 {
		t.Fatalf("cancelled submission: %v", err)
	}
	done := make(chan error, 1)
	go func() {
		_, err := client.FocusSession(ctx, "ssh", conn.ID, "", 5*time.Second, io.Discard)
		done <- err
	}()
	select {
	case target := <-focus:
		if target.SessionID != "" || target.CommandID == 0 || target.ConnectionID != conn.ID {
			t.Fatalf("unexpected target %+v", target)
		}
		if len(pending) != 1 {
			t.Fatalf("pending events: %d", len(pending))
		}
		review, err := server.PendingApproval(ctx, <-pending)
		if err != nil || review.Target != target || review.Operation != "SSH 新建终端" {
			t.Fatalf("review: %+v %v", review, err)
		}
		if err := server.DecideApproval(ctx, review, true); err != nil {
			t.Fatal(err)
		}
	case err := <-done:
		t.Fatalf("unexpected completion: %v", err)
	case <-time.After(3 * time.Second):
		t.Fatal("no session prompt")
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if len(focus) != 1 {
		t.Fatal("no ready session")
	}
	selected := <-focus
	defer server.sshService.CloseSession(1, selected.SessionID)
	var stderr bytes.Buffer
	var result ssh.ExecOutcome
	err = client.Submit(ctx, "ssh", conn.ID, selected.SessionID, 0, map[string]any{"command": "echo ok"}, &result, &stderr)
	if err == nil || !bytes.Contains(stderr.Bytes(), []byte("触发交互式选择框（Ask User / User Input）")) || len(remote.Commands()) != 0 {
		t.Fatalf("unconfirmed command: %v, %s", err, stderr.String())
	}
	if len(pending) != 0 {
		t.Fatal("precheck or session polling emitted a notification")
	}
	command, err := server.sshService.Exec(ctx, 1, conn.ID, ssh.ExecRequest{Command: "echo demo", SessionID: selected.SessionID})
	if err != nil || command.Status != "pending" || len(pending) != 1 {
		t.Fatalf("pending exec: %+v %v", command, err)
	}
	review, err := server.PendingApproval(ctx, <-pending)
	if err != nil || review.Target.SessionID != selected.SessionID || review.Details != "echo demo" || review.ID != command.ID {
		t.Fatalf("exec review: %+v %v", review, err)
	}
	if err := server.DecideApproval(ctx, review, false); err != nil || len(remote.Commands()) != 0 {
		t.Fatalf("reject exec: %v", err)
	}
	for _, kind := range []string{"upload", "download"} {
		entry, err := server.sshService.RequestTransfer(ctx, 1, conn.ID, ssh.TransferRequest{Kind: kind, Path: "/tmp/demo"})
		if err != nil || entry.Status != "pending" || len(pending) != 1 {
			t.Fatalf("pending %s: %+v %v", kind, entry, err)
		}
		review, err := server.PendingApproval(ctx, <-pending)
		if err != nil || review.ID != entry.ID || !strings.Contains(review.Details, "/tmp/demo") {
			t.Fatalf("transfer review: %+v %v", review, err)
		}
		if _, err := server.sshService.Reject(ctx, 1, entry.ID); err != nil {
			t.Fatal(err)
		}
		if err := server.DecideApproval(ctx, review, true); !errors.Is(err, ErrNotPending) {
			t.Fatalf("notification overrode an in-app decision: %v", err)
		}
	}
	input.Name, input.ExecPolicy = "direct", "audit"
	direct, err := server.sshService.CreateConnection(ctx, 1, input)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.FocusSession(ctx, "ssh", direct.ID, selected.SessionID, 0, io.Discard); err == nil {
		t.Fatal("wrong connection accepted")
	}
	if err := client.AskWindows(ctx, "ssh", direct.ID, time.Second, body, io.Discard); err == nil || len(prompts) != 0 || len(remote.Commands()) != 0 {
		t.Fatal("notification mode should stop for direct execution")
	}
	if err := client.Submit(ctx, "ssh", direct.ID, "", 0, map[string]any{"command": "echo demo", "requireApproval": true, "confirmToken": "old"}, &result, &stderr); err == nil || len(remote.Commands()) != 0 {
		t.Fatal("changed approval policy allowed a direct execution")
	}
	if err := client.Submit(ctx, "ssh", direct.ID, "", 0, map[string]any{"command": "echo ok"}, &result, &stderr); err != nil || result.Status != "success" || len(remote.Commands()) != 1 || len(pending) != 0 {
		t.Fatalf("audit exec: %+v %v", result, err)
	}
	items, err := server.sshService.ListSessions(ctx, 1, direct.ID)
	if err != nil || len(items) != 1 {
		t.Fatalf("sessions: %+v %v", items, err)
	}
	defer server.sshService.CloseSession(1, items[0].SessionID)
}
