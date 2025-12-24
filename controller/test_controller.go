package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"abshar-test/service"
)

func Test(c *gin.Context) {

	valueStr := c.Query("value")
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid number"})
		return
	}

	result := service.TestService(value)
	c.JSON(http.StatusOK, gin.H{"result": result})
}