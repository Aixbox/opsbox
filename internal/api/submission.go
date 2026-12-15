package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"opsbox/internal/api/response"
	"opsbox/internal/platform/opscheck"
	redisops "opsbox/internal/redis"
	sqlops "opsbox/internal/sql"
	"opsbox/internal/ssh"
)

func (server *Server) SetSubmissionHandler(handler func(context.Context, Approval) (bool, error)) {
	server.askSubmission = handler
}

type submissionRequest struct {
	Module       string          `json:"module" binding:"required,oneof=ssh sql redis"`
	ConnectionID int64           `json:"connectionId" binding:"gt=0"`
	Operation    json.RawMessage `json:"operation" binding:"required"`
}

func (server *Server) confirmSubmission(request *gin.Context) {
	if server.askSubmission == nil {
		response.Error(request, http.StatusServiceUnavailable, "NOTIFICATIONS_UNAVAILABLE", "当前桌面应用不支持 Windows 提交确认", nil)
		return
	}
	var input submissionRequest
	if request.ShouldBindJSON(&input) != nil {
		response.Error(request, http.StatusBadRequest, "INVALID_REQUEST", "提交确认参数无效", nil)
		return
	}
	ctx := request.Request.Context()
	review, check, err := server.checkSubmission(ctx, input)
	if err != nil || check.Action != opscheck.ActionApproval || check.Token == "" {
		response.Error(request, http.StatusConflict, "NOT_APPROVAL", "预检未通过或操作无需审批，未提交", nil)
		return
	}
	confirmed, err := server.askSubmission(ctx, review)
	if err != nil {
		response.Error(request, http.StatusServiceUnavailable, "NOTIFICATIONS_UNAVAILABLE", "Windows 通知不可用，请检查 opsbox 的通知设置。未提交操作", nil)
		return
	}
	if !confirmed || ctx.Err() != nil {
		response.Error(request, http.StatusConflict, "SUBMISSION_CANCELLED", "已取消提交或确认超时", nil)
		return
	}
	response.JSON(request, http.StatusOK, "OK", "success", gin.H{"confirmed": true, "token": check.Token})
}

func (server *Server) checkSubmission(ctx context.Context, input submissionRequest) (Approval, opscheck.Outcome, error) {
	review := Approval{Pending: opscheck.Pending{Module: input.Module, ConnectionID: input.ConnectionID, CreatedAt: time.Now().UnixMilli()}}
	var check opscheck.Outcome
	switch input.Module {
	case "ssh":
		var command ssh.ExecRequest
		if err := json.Unmarshal(input.Operation, &command); err != nil {
			return review, check, err
		}
		conn, err := server.sshService.GetConnection(ctx, input.ConnectionID)
		if err != nil {
			return review, check, err
		}
		review.ConnectionName, review.Operation, review.Details = conn.Name, "SSH 执行命令", strings.TrimSpace(command.Command)
		if command.PTY {
			review.Operation += "（PTY）"
		}
		check, err = server.sshService.CheckExec(ctx, input.ConnectionID, command)
		return review, check, err
	case "sql":
		var query sqlops.QueryRequest
		if err := json.Unmarshal(input.Operation, &query); err != nil {
			return review, check, err
		}
		conn, err := server.sqlService.GetConnection(ctx, input.ConnectionID)
		if err != nil {
			return review, check, err
		}
		review.ConnectionName, review.Operation, review.Details = conn.Name, "SQL 写操作", strings.TrimSpace(query.SQL)
		if query.Tx {
			review.Operation += "（事务）"
		}
		check, err = server.sqlService.CheckQuery(ctx, input.ConnectionID, query)
		return review, check, err
	case "redis":
		var command redisops.ExecRequest
		if err := json.Unmarshal(input.Operation, &command); err != nil {
			return review, check, err
		}
		conn, err := server.redisService.GetConnection(ctx, input.ConnectionID)
		if err != nil {
			return review, check, err
		}
		check, err = server.redisService.CheckExec(ctx, input.ConnectionID, command)
		args, _ := json.Marshal(command.Args)
		review.ConnectionName, review.Operation, review.Details = conn.Name, "Redis 写命令", string(args)
		return review, check, err
	}
	return review, check, ErrNotPending
}
