package main

import (
	"gestaocamara/internal/routers"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	routers.SetupRoutes(router)
	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Bem-vindo ao Gerenciador de Câmara Frigorífica"})
	})
	router.Run() // :8080
}
