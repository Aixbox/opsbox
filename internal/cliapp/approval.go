package cliapp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// 审批预检协议的 CLI 侧共享逻辑：三个运维 CLI（sshctl / sqlctl / redisctl）一致。
//
// 流程（对 AI agent）：
//  1. 直接执行命令。平台判定需要审批且未携带预检令牌时返回 *_CHECK_REQUIRED（退出码 5），
//     错误输出里已包含判定原因、预检令牌与下一步指引——这次被拒的响应本身就是预检结果。
//  2. 向用户完整展示命令与影响，取得明确确认。
//  3. 原样重跑同一条命令并加 --confirm-token <token>；命令进入平台待批队列，
//     用户在 opsbox 窗口的「待批准」里批准后才会真正执行。
//
// 也可以用 --check 显式预检（不执行、无副作用），在执行前就知道判定结果。

// IsCheckRequired 判断错误是否为审批预检拦截（*_CHECK_REQUIRED）。
func IsCheckRequired(err error) bool {
	return strings.HasSuffix(APIErrorCode(err), "_CHECK_REQUIRED")
}

func (client *Client) AskWindows(ctx context.Context, module string, id int64, wait time.Duration, body map[string]any, stderr io.Writer) error {
	if wait <= 0 || body["confirmToken"] != nil {
		return Exit(ExitAPI, "--ask-windows 需要正数 --wait，且不能与 --confirm-token 同用")
	}
	deadline, cancel := context.WithTimeout(ctx, min(wait, 5*time.Minute))
	defer cancel()
	request := map[string]any{"module": module, "connectionId": id, "operation": body}
	var result struct {
		Confirmed bool   `json:"confirmed"`
		Token     string `json:"token"`
	}
	fmt.Fprintln(stderr, "正在请求 opsbox 右下角 Windows 通知确认提交。未收到横幅时可查看通知中心。")
	status, err := client.Do(deadline, http.MethodPost, "/ui/confirm-submission", request, &result)
	if deadline.Err() != nil {
		return Exit(ExitRejected, "提交确认已取消或超时，未提交操作")
	}
	if err != nil {
		switch status {
		case http.StatusNotFound:
			return Exit(ExitAPI, "当前 opsbox 不支持 Windows 提交确认，请升级桌面应用")
		case http.StatusConflict:
			return Exit(ExitRejected, "%v", err)
		}
		return err
	}
	if !result.Confirmed || result.Token == "" {
		return Exit(ExitRejected, "未收到明确确认，未提交操作")
	}
	body["confirmToken"] = result.Token
	body["requireApproval"] = true
	return nil
}

func (c *Client) Submit(ctx context.Context, module string, id int64, sessionID string, wait time.Duration, body map[string]any, out any, stderr io.Writer) error {
	operation := "exec"
	if module == "sql" {
		operation = "query"
	}
	path := fmt.Sprintf("/api/v1/%s/connections/%d/%s", module, id, operation)
	if module == "ssh" && body["confirmToken"] == nil {
		var check CheckOutcome
		if _, err := c.Do(ctx, http.MethodPost, path+"/check", body, &check); err != nil {
			return err
		}
		if check.Action == "approval" {
			if check.Token == "" {
				return Exit(ExitAPI, "预检未返回确认令牌，未提交操作")
			}
			return reportApproval(check, "--confirm-token", stderr)
		}
		if check.Action != "execute" {
			return Exit(ExitRejected, "操作未获允许：%s", check.Reason)
		}
	}
	selected, err := c.FocusSession(ctx, module, id, sessionID, wait, stderr)
	if err != nil {
		return err
	}
	if module == "ssh" {
		body["sessionId"] = selected
	}
	_, err = c.Do(ctx, http.MethodPost, path, body, out)
	if IsCheckRequired(err) {
		return ReportCheckRequired(err, "--confirm-token", stderr)
	}
	return err
}

// ReportCheckOutcome 输出预检结果并返回进程退出错误：
// execute 返回 nil；approval 返回 ExitApprovalNeeded；blocked 返回 ExitRejected。
func ReportCheckOutcome(check CheckOutcome, stdout, stderr io.Writer, asJSON bool) error {
	if asJSON {
		_ = json.NewEncoder(stdout).Encode(check)
	}
	switch check.Action {
	case "execute":
		if !asJSON {
			fmt.Fprintf(stderr, "%s\n", check.Guidance)
		}
		return nil
	case "approval":
		if !asJSON {
			fmt.Fprintf(stderr, "%s\n预检令牌：%s\n（--check 仅预检。确认提交方式二选一，--confirm-token 或 --ask-windows）\n", check.Guidance, check.Token)
		}
		return &ExitError{Code: ExitApprovalNeeded}
	default: // blocked
		if !asJSON {
			fmt.Fprintf(stderr, "%s\n", check.Guidance)
		}
		return &ExitError{Code: ExitRejected}
	}
}

// ReportCheckRequired 输出 CHECK_REQUIRED 携带的预检结果与重试指引，恒返回 ExitApprovalNeeded。
// confirmFlag 是本 CLI 的确认标志名（--confirm-token）。
func ReportCheckRequired(err error, confirmFlag string, stderr io.Writer) error {
	var check CheckOutcome
	if !DecodeAPIErrorData(err, &check) {
		return err
	}
	return reportApproval(check, confirmFlag, stderr)
}

func reportApproval(check CheckOutcome, confirmFlag string, stderr io.Writer) error {
	fmt.Fprintf(stderr, "%s\n预检令牌：%s\n（未提交。二选一：用户已明确确认时加 %s %s 原样重提，或仅加 --ask-windows 等待系统通知确认。不要重复提交）\n",
		check.Guidance, check.Token, confirmFlag, check.Token)
	return &ExitError{Code: ExitApprovalNeeded}
}

// DoCheck 调用预检接口并输出结果（--check 标志的实现）。
func DoCheck(ctx context.Context, client *Client, path string, body any, stdout, stderr io.Writer, asJSON bool) error {
	var check CheckOutcome
	if _, err := client.Do(ctx, http.MethodPost, path, body, &check); err != nil {
		return err
	}
	return ReportCheckOutcome(check, stdout, stderr, asJSON)
}
