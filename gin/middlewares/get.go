package middlewares

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

func TestGet(c *gin.Context) {
	fmt.Print(c)
}
