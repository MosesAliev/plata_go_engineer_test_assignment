package router

import (
	"io"

	"plata_go_engineer_test_assignment/internal/handlers"
	"plata_go_engineer_test_assignment/internal/logger"

	"github.com/gin-gonic/gin"
)

func SetupRouter(h *handlers.Handlers) *gin.Engine {
	r := gin.New()
	r.Use(logger.LogRequest, gin.CustomRecoveryWithWriter(io.Discard, logger.RecoverRequest))
	r.POST("/update", h.Update)
	r.GET("/get_update_by_id", h.GetUpdateByID)
	r.GET("/get_last_quote", h.GetLastQuote)
	return r
}
