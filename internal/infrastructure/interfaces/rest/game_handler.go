package rest

import (
	"GList/internal/application/dto"
	"GList/internal/application/service"
	"net/http"
	"strconv"
	"strings"

	pkgErrors "GList/pkg/errors"

	"github.com/gin-gonic/gin"
)

// GameHandler 游戏 HTTP 处理器
type GameHandler struct {
	service *service.GameService
}

// NewGameHandler 创建游戏处理器
func NewGameHandler(service *service.GameService) *GameHandler {
	return &GameHandler{service: service}
}

// RegisterRoutes 注册路由
func (h *GameHandler) RegisterRoutes(r *gin.RouterGroup) {
	games := r.Group("/games")
	games.Use(func(c *gin.Context) {
		c.Header("X-Gosling-Data-Mode", "demo")
		if c.Request.Method == http.MethodPost && strings.HasSuffix(c.Request.URL.Path, "/sync") {
			c.Header("X-Gosling-Sync-Source", "legacy-noop")
		}
		c.Next()
	})
	{
		games.GET("", h.SearchGames)
		games.GET("/:id", h.GetGame)
		games.POST("", h.CreateGame)
		games.PUT("/:id", h.UpdateGame)
		games.DELETE("/:id", h.DeleteGame)
		games.PUT("/:id/price", h.UpdatePrice)
		games.POST("/:id/sync", h.SyncFromSteam)
	}

	// 特殊查询
	r.GET("/games/on-sale", h.GetOnSaleGames)
	r.GET("/games/top-rated", h.GetTopRatedGames)
}

// GetGame 获取游戏详情
// @Summary 获取游戏详情
// @Tags Games
// @Accept json
// @Produce json
// @Param id path string true "游戏ID"
// @Success 200 {object} dto.GameDTO
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/games/{id} [get]
func (h *GameHandler) GetGame(c *gin.Context) {
	gameID := c.Param("id")

	game, err := h.service.GetGameByID(c.Request.Context(), gameID)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, game)
}

// SearchGames 搜索游戏
// @Summary 搜索游戏
// @Tags Games
// @Accept json
// @Produce json
// @Param query query string false "搜索关键词"
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(20)
// @Success 200 {object} dto.GameListDTO
// @Router /api/v1/games [get]
func (h *GameHandler) SearchGames(c *gin.Context) {
	var req dto.GameSearchRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Code:    invalidRequestCode,
			Message: err.Error(),
		})
		return
	}

	result, err := h.service.SearchGames(c.Request.Context(), &req)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

// CreateGame 创建游戏
// @Summary 创建游戏
// @Tags Games
// @Accept json
// @Produce json
// @Param game body dto.GameCreateRequest true "游戏信息"
// @Success 201 {object} dto.GameDTO
// @Failure 400 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Router /api/v1/games [post]
func (h *GameHandler) CreateGame(c *gin.Context) {
	var req dto.GameCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Code:    invalidRequestCode,
			Message: err.Error(),
		})
		return
	}

	game, err := h.service.CreateGame(c.Request.Context(), &req)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, game)
}

// UpdateGame 更新游戏
// @Summary 更新游戏
// @Tags Games
// @Accept json
// @Produce json
// @Param id path string true "游戏ID"
// @Param game body dto.GameUpdateRequest true "更新信息"
// @Success 200 {object} dto.GameDTO
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/games/{id} [put]
func (h *GameHandler) UpdateGame(c *gin.Context) { //nolint:dupl // bind+call+respond 与 UpdatePrice 结构相似
	gameID := c.Param("id")

	var req dto.GameUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Code:    invalidRequestCode,
			Message: err.Error(),
		})
		return
	}

	game, err := h.service.UpdateGame(c.Request.Context(), gameID, &req)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, game)
}

// DeleteGame 删除游戏
// @Summary 删除游戏
// @Tags Games
// @Accept json
// @Produce json
// @Param id path string true "游戏ID"
// @Success 204 "No Content"
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/games/{id} [delete]
func (h *GameHandler) DeleteGame(c *gin.Context) {
	gameID := c.Param("id")

	if err := h.service.DeleteGame(c.Request.Context(), gameID); err != nil {
		handleError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

// UpdatePrice 更新游戏价格
// @Summary 更新游戏价格
// @Tags Games
// @Accept json
// @Produce json
// @Param id path string true "游戏ID"
// @Param price body dto.PriceUpdateRequest true "价格信息"
// @Success 200 {object} dto.GameDTO
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/games/{id}/price [put]
func (h *GameHandler) UpdatePrice(c *gin.Context) { //nolint:dupl // bind+call+respond 与 UpdateGame 结构相似
	gameID := c.Param("id")

	var req dto.PriceUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Code:    invalidRequestCode,
			Message: err.Error(),
		})
		return
	}

	game, err := h.service.UpdateGamePrice(c.Request.Context(), gameID, &req)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, game)
}

// SyncFromSteam 从 Steam 同步游戏数据
// @Summary 从 Steam 同步游戏数据
// @Tags Games
// @Accept json
// @Produce json
// @Param id path string true "Steam AppID"
// @Success 200 {object} dto.GameDTO
// @Router /api/v1/games/{id}/sync [post]
func (h *GameHandler) SyncFromSteam(c *gin.Context) {
	gameID := c.Param("id")

	game, err := h.service.SyncFromSteam(c.Request.Context(), gameID)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, game)
}

// GetOnSaleGames 获取打折游戏
// @Summary 获取打折游戏
// @Tags Games
// @Accept json
// @Produce json
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(20)
// @Success 200 {object} dto.GameListDTO
// @Router /api/v1/games/on-sale [get]
func (h *GameHandler) GetOnSaleGames(c *gin.Context) {
	c.Header("X-Gosling-Data-Mode", "demo")
	page := atoiOrDefault(c.DefaultQuery("page", "1"), 1)
	pageSize := atoiOrDefault(c.DefaultQuery("page_size", "20"), 20)

	result, err := h.service.GetOnSaleGames(c.Request.Context(), page, pageSize)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

// GetTopRatedGames 获取评分最高的游戏
// @Summary 获取评分最高的游戏
// @Tags Games
// @Accept json
// @Produce json
// @Param limit query int false "数量限制" default(10)
// @Success 200 {array} dto.GameDTO
// @Router /api/v1/games/top-rated [get]
func (h *GameHandler) GetTopRatedGames(c *gin.Context) {
	c.Header("X-Gosling-Data-Mode", "demo")
	limit := atoiOrDefault(c.DefaultQuery("limit", "10"), 10)

	games, err := h.service.GetTopRatedGames(c.Request.Context(), limit)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, games)
}

// ErrorResponse 错误响应
type ErrorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// invalidRequestCode 表示请求参数无效的错误码
const invalidRequestCode = "INVALID_REQUEST"

// atoiOrDefault 解析字符串为整数，失败时返回默认值
func atoiOrDefault(s string, def int) int {
	v, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return v
}

// handleError 统一错误处理
func handleError(c *gin.Context, err error) {
	switch {
	case pkgErrors.Is(err, pkgErrors.ErrGameNotFound):
		c.JSON(http.StatusNotFound, ErrorResponse{
			Code:    "GAME_NOT_FOUND",
			Message: "Game not found",
		})
	case pkgErrors.Is(err, pkgErrors.ErrDuplicateGame):
		c.JSON(http.StatusConflict, ErrorResponse{
			Code:    "GAME_EXISTS",
			Message: "Game already exists",
		})
	case pkgErrors.Is(err, pkgErrors.ErrInvalidGameID):
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Code:    "INVALID_GAME_ID",
			Message: "Invalid game ID",
		})
	case pkgErrors.Is(err, pkgErrors.ErrInvalidInput):
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Code:    invalidRequestCode,
			Message: "Invalid request parameters",
		})
	case pkgErrors.Is(err, pkgErrors.ErrInvalidPrice):
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Code:    "INVALID_PRICE",
			Message: "Invalid price value",
		})
	default:
		// 检查是否为领域错误
		var domainErr *pkgErrors.DomainError
		if pkgErrors.As(err, &domainErr) {
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Code:    domainErr.Code,
				Message: domainErr.Message,
			})
			return
		}

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code:    "INTERNAL_ERROR",
			Message: "Internal server error",
		})
	}
}
