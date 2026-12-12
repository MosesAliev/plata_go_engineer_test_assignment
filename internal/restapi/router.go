package restapi

import "github.com/gin-gonic/gin"

func SetupRouter() *gin.Engine {
	h := NewHandlers()
	r := gin.Default()
	r.POST("/update", h.Update)
	r.GET("/get_update_by_id", h.GetUpdateByID)
	r.GET("/get_last_quote", h.GetLastQuote)
	return r
}
