package api

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"opsbox/internal/api/response"
)

type SessionTarget struct {
	Module       string `json:"module" binding:"required,oneof=ssh sql redis"`
	ConnectionID int64  `json:"connectionId" binding:"gt=0"`
	SessionID    string `json:"sessionId,omitempty"`
	CommandID    int64  `json:"commandId,omitempty" binding:"min=0"`
}

func (s *Server) focusSession(c *gin.Context) {
	var target SessionTarget
	if c.ShouldBindJSON(&target) != nil || (target.CommandID != 0 && (target.Module != "ssh" || target.SessionID != "")) {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "会话参数无效", nil)
		return
	}
	if s.showSession == nil {
		response.Error(c, http.StatusServiceUnavailable, "UI_UNAVAILABLE", "桌面窗口尚未就绪", nil)
		return
	}
	key := fmt.Sprintf("%s:%d:%d:%s", target.Module, target.ConnectionID, target.CommandID, target.SessionID)
	value, err, _ := s.opening.Do(key, func() (any, error) {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(c.Request.Context()), 30*time.Second)
		defer cancel()
		return s.ensureSession(ctx, target)
	})
	if err != nil {
		response.Error(c, http.StatusConflict, "SESSION_UNAVAILABLE", err.Error(), nil)
		return
	}
	target = value.(SessionTarget)
	s.showSession(target)
	status := http.StatusOK
	if target.CommandID != 0 {
		status = http.StatusAccepted
	}
	response.JSON(c, status, "OK", "success", target)
}

func (s *Server) ensureSession(ctx context.Context, target SessionTarget) (SessionTarget, error) {
	var err error
	switch target.Module {
	case "ssh":
		target.SessionID, target.CommandID, err = s.sshService.EnsureSession(ctx, target.ConnectionID, target.SessionID, target.CommandID)
	case "sql":
		target.SessionID, err = s.sqlService.EnsureSession(ctx, target.ConnectionID, target.SessionID)
	case "redis":
		target.SessionID, err = s.redisService.EnsureSession(ctx, target.ConnectionID, target.SessionID)
	}
	return target, err
}
