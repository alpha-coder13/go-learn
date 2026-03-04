package main

import (
	"net/http"

	"github.com/alpha-coder13/go-learn/gin/middlewares"
	"github.com/gin-gonic/gin"
)

var (
	NetWorkObject *gin.Engine
)

func main() {
	NetWorkObject = gin.Default()
	NetWorkObject.Use(middlewares.TestGet)
	NetWorkObject.GET("/hi", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "hi, from gin",
		})
	})
	NetWorkObject.Run()
}
