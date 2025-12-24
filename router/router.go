package router

import (
	"github.com/gin-gonic/gin"
	"abshar-test/controller"
)

func SetupRouter() *gin.Engine {

	r := gin.Default()
	r.GET("/distance-cost", controller.DistanceCost)

	return r
}