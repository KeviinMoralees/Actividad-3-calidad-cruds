package handlers

import (
	"github.com/gin-gonic/gin"
)

type HelloHandler struct{}

func NewHelloHandler() *HelloHandler {
	return &HelloHandler{}
}

func (h *HelloHandler) HandleHello(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "Hello",
	})
}
