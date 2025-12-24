package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"abshar-test/service"
	"abshar-test/dto"
)

func DistanceCost(c *gin.Context) {

	var req dto.DistanceRequest

	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cost, err := service.CalculateDistanceCost(req.Lat1, req.Lng1, req.Lat2, req.Lng2)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error})
		return
	}

	c.JSON(http.StatusOK, gin.H{"cost": cost})


}