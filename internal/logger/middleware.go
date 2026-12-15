package logger

import (
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/gin-gonic/gin"
)

func RecoverRequest(c *gin.Context, _ any) {
	slog.Error("Паника при обработке HTTP-запроса", "route", c.FullPath(), "stack", string(debug.Stack()))
	c.AbortWithStatus(http.StatusInternalServerError)
}

func LogRequest(c *gin.Context) {
	start := time.Now()
	c.Next()
	status := c.Writer.Status()
	level := slog.LevelInfo
	if status >= http.StatusInternalServerError {
		level = slog.LevelError
	}
	slog.Log(c.Request.Context(), level, "HTTP-запрос обработан",
		"method", c.Request.Method, "route", c.FullPath(), "status", status,
		"duration_ms", time.Since(start).Seconds()*1000)
}
