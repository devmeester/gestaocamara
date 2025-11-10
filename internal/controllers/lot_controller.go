package controllers

import (
	"gestaocamara/internal/models"
	"gestaocamara/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

func InserirLote(c *gin.Context) {
	var lote models.Lote
	if err := c.ShouldBindJSON(&lote); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	rack, andar, prat, ok := services.InserirLote(lote)
	if !ok {
		c.JSON(http.StatusConflict, gin.H{"error": "Sem espaço disponível"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"rack": rack + 1, "andar": andar + 1, "prateleira": prat + 1, "lote": lote,
	})
}

func ListarLotes(c *gin.Context) {
	c.JSON(http.StatusOK, services.ListarLotes())
}

func BuscarLote(c *gin.Context) {
	id := c.Param("id")
	rack, andar, prat, loteIdx, ok := services.BuscarLote(id)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "Lote não encontrado"})
		return
	}
	lote := services.Camara.Racks[rack].Andares[andar].Prateleiras[prat].Lotes[loteIdx]
	c.JSON(http.StatusOK, gin.H{
		"rack": rack + 1, "andar": andar + 1, "prateleira": prat + 1, "posicao_lote": loteIdx + 1, "lote": lote,
	})
}

func RemoverLote(c *gin.Context) {
	id := c.Param("id")
	ok := services.RemoverLote(id)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "Lote não encontrado"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Lote removido"})
}
