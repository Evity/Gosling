package api

import (
	"game-service/internal/game/application"

	"github.com/gin-gonic/gin"
)

type GameHandler struct {
	service *application.GameService
}

func NewGameHandler(service *application.GameService) *GameHandler {
	return &GameHandler{service: service}
}

func (h *GameHandler) GetGame(c *gin.Context) {
	gameID := c.Param("id")

	game, err := h.service.GetGameDetails(c.Request.Context(), gameID)
	if err != nil {
		c.JSON(404, gin.H{"error": "Game not found"})
		return
	}

	c.JSON(200, game)
}
