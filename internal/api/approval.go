package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"opsbox/internal/platform/opscheck"
)

var ErrNotPending = errors.New("审批请求已变更或不再待批")

type Approval struct {
	opscheck.Pending
	Target         SessionTarget
	ConnectionName string
	Operation      string
	Details        string
}

func (server *Server) SetPendingHandler(handler opscheck.PendingHandler) {
	server.sshService.OnPending = handler
	server.sqlService.OnPending = handler
	server.redisService.OnPending = handler
}

func (server *Server) PendingApproval(ctx context.Context, request opscheck.Pending) (Approval, error) {
	review := Approval{Pending: request, Target: SessionTarget{Module: request.Module, ConnectionID: request.ConnectionID}}
	var status string
	var connectionID int64
	var createdAt time.Time
	switch request.Module {
	case "ssh":
		entry, err := server.sshService.GetLog(ctx, request.ID)
		if err != nil {
			return Approval{}, err
		}
		status, connectionID, createdAt = entry.Status, entry.ConnectionID, entry.CreatedAt
		review.ConnectionName = entry.ConnectionName
		switch entry.Kind {
		case "session":
			review.Operation = "SSH 新建终端"
			review.Details = "允许发起方建立交互式终端会话。"
			review.Target.CommandID = request.ID
		case "exec":
			review.Operation, review.Details = "SSH 执行命令", entry.Command
			review.Target.SessionID = entry.Options.SessionID
		case "upload":
			review.Operation = "SSH 上传文件"
			review.Details = fmt.Sprintf("远端路径：%s（%d 字节）", entry.Command, entry.Options.TotalBytes)
		case "download":
			review.Operation, review.Details = "SSH 下载文件", "远端路径："+entry.Command
		default:
			return Approval{}, ErrNotPending
		}
	case "sql":
		entry, err := server.sqlService.GetLog(ctx, request.ID)
		if err != nil {
			return Approval{}, err
		}
		status, connectionID, createdAt = entry.Status, entry.ConnectionID, entry.CreatedAt
		review.ConnectionName = entry.ConnectionName
		review.Operation, review.Details = "SQL 写操作", entry.Statements
		if entry.Options.Tx {
			review.Operation += "（事务）"
		}
	case "redis":
		entry, err := server.redisService.GetLog(ctx, request.ID)
		if err != nil {
			return Approval{}, err
		}
		status, connectionID, createdAt = entry.Status, entry.ConnectionID, entry.CreatedAt
		review.ConnectionName = entry.ConnectionName
		args, err := json.Marshal(entry.Options.Args)
		if err != nil || len(entry.Options.Args) == 0 {
			return Approval{}, ErrNotPending
		}
		review.Operation, review.Details = "Redis 写命令", string(args)
	default:
		return Approval{}, ErrNotPending
	}
	if status != "pending" || connectionID != request.ConnectionID || createdAt.UnixMilli() != request.CreatedAt {
		return Approval{}, ErrNotPending
	}
	return review, nil
}

func (server *Server) DecideApproval(ctx context.Context, shown Approval, approve bool) error {
	current, err := server.PendingApproval(ctx, shown.Pending)
	if err != nil {
		return err
	}
	if current != shown {
		return ErrNotPending
	}
	const localUserID = 1
	switch shown.Module {
	case "ssh":
		decide := server.sshService.Reject
		if approve {
			decide = server.sshService.Approve
		}
		_, err = decide(ctx, localUserID, shown.ID)
	case "sql":
		decide := server.sqlService.Reject
		if approve {
			decide = server.sqlService.Approve
		}
		_, err = decide(ctx, localUserID, shown.ID)
	case "redis":
		decide := server.redisService.Reject
		if approve {
			decide = server.redisService.Approve
		}
		_, err = decide(ctx, localUserID, shown.ID)
	}
	return err
}
