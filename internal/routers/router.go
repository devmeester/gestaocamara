package routers

import (
	"gestaocamara/internal/controllers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {
	router.POST("/lotes", controllers.InserirLote)
	router.GET("/lotes", controllers.ListarLotes)
	router.GET("/lotes/:id", controllers.BuscarLote)
	router.DELETE("/lotes/:id", controllers.RemoverLote)
}
