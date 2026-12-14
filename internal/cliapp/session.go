package cliapp

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

type sessionTarget struct {
	Module       string `json:"module"`
	ConnectionID int64  `json:"connectionId"`
	SessionID    string `json:"sessionId,omitempty"`
	CommandID    int64  `json:"commandId,omitempty"`
}

func (c *Client) FocusSession(ctx context.Context, module string, id int64, sessionID string, wait time.Duration, stderr io.Writer) (string, error) {
	request := sessionTarget{Module: module, ConnectionID: id, SessionID: sessionID}
	for {
		var target sessionTarget
		openCtx, cancel := context.WithTimeout(ctx, 35*time.Second)
		status, err := c.Do(openCtx, http.MethodPost, "/ui/session", request, &target)
		cancel()
		if err != nil {
			if status == http.StatusNotFound {
				return "", Exit(ExitAPI, "当前 opsbox 不支持自动会话，请同步升级桌面应用和 CLI")
			}
			if APIErrorCode(err) == "SESSION_UNAVAILABLE" {
				return "", Exit(ExitRejected, "%v", err)
			}
			return "", err
		}
		if target.Module != module || target.ConnectionID != id || (sessionID != "" && target.SessionID != sessionID) {
			return "", Exit(ExitAPI, "桌面应用返回的会话与目标不一致")
		}
		if status == http.StatusOK && target.SessionID != "" {
			return target.SessionID, nil
		}
		if status != http.StatusAccepted || module != "ssh" || target.CommandID <= 0 || request.CommandID != 0 {
			return "", Exit(ExitAPI, "桌面应用未返回有效会话")
		}
		request.CommandID = target.CommandID
		fmt.Fprintf(stderr, "终端请求 #%d 等待批准，请在 opsbox 或 Windows 通知中处理。\n", target.CommandID)
		if err := c.waitForSession(ctx, target.CommandID, wait); err != nil {
			return "", err
		}
	}
}

func (c *Client) waitForSession(ctx context.Context, id int64, wait time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, wait)
	defer cancel()
	for ctx.Err() == nil {
		var entry struct {
			Status string `json:"status"`
		}
		_, err := c.Do(ctx, http.MethodGet, fmt.Sprintf("/api/v1/ssh/commands/%d", id), nil, &entry)
		if ctx.Err() != nil {
			break
		}
		if err != nil {
			return err
		}
		switch entry.Status {
		case "approved":
			return nil
		case "pending":
			_ = Sleep(ctx, time.Second)
		default:
			return Exit(ExitRejected, "终端请求 #%d 未获批准（%s），未提交操作", id, entry.Status)
		}
	}
	return Exit(ExitRejected, "已停止等待终端请求 #%d，未提交操作", id)
}
