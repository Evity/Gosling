package api

import (
	"GList/internal/application/service"

	"github.com/gin-gonic/gin"
)

type GameHandler struct {
	service *service.GameService
}

func NewGameHandler(svc *service.GameService) *GameHandler {
	return &GameHandler{service: svc}
}

func (h *GameHandler) GetGame(c *gin.Context) {
	gameID := c.Param("id")

	game, err := h.service.GetGameByID(c.Request.Context(), gameID)
	if err != nil {
		c.JSON(404, gin.H{"error": "Game not found"})
		return
	}

	c.JSON(200, game)
}
