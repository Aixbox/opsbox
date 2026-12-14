package localui

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"opsbox/internal/api/response"
)

func Source(c *gin.Context) string {
	if c.GetHeader("Origin") == "" {
		return "cli"
	}
	return "web"
}

func Require(c *gin.Context) {
	if Source(c) != "web" {
		c.Abort()
		response.Error(c, http.StatusForbidden, "FORBIDDEN", "此操作只能在 opsbox 窗口中完成", nil)
	}
}
