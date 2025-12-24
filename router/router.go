package router

import (
	"github.com/gin-gonic/gin"
	"abshar-test/controller"
)

func SetupRouter() *gin.Engine {

	r := gin.Default()
	r.GET("/test", controller.Test)

	return r
}