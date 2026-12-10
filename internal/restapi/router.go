package restapi

import "github.com/gin-gonic/gin"

func SetupRouter() *gin.Engine {
	r := gin.Default()
	r.POST("/update")
	r.GET("/get_quotation_by_id")
	r.GET("/get_last_quotation")
	return r
}
