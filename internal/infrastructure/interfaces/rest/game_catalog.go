package rest

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"GList/internal/application/dto"
	"GList/internal/application/gamecatalog"
	"GList/internal/domain/repo"

	"github.com/gin-gonic/gin"
)

const catalogSourceNotConfiguredCode = "SOURCE_NOT_CONFIGURED"

type GameCatalogHandler struct {
	service *gamecatalog.Service
}

func NewGameCatalogHandler(service *gamecatalog.Service) *GameCatalogHandler {
	return &GameCatalogHandler{service: service}
}

func (h *GameCatalogHandler) RegisterRoutes(r *gin.RouterGroup) {
	catalog := r.Group("/game-catalog")
	catalog.GET("/sources", h.Sources)
	catalog.GET("/search", h.Search)
	catalog.POST("/imports", h.Import)
	catalog.GET("/games", h.List)
	catalog.GET("/games/:id", h.Game)
	catalog.PATCH("/games/:id/fields", h.UpdateFields)
	catalog.PUT("/games/:id/links/:provider", h.UpdateLink)
	catalog.POST("/games/:id/sync-jobs", h.CreateSyncJob)
	catalog.GET("/jobs", h.Jobs)
	catalog.GET("/jobs/:job_id", h.Job)
	catalog.POST("/jobs/:job_id/cancel", h.CancelJob)
}

func (h *GameCatalogHandler) Sources(c *gin.Context) {
	response, err := h.service.Sources(c.Request.Context(), c.Query("mode"))
	if err != nil {
		catalogHandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, response)
}

func (h *GameCatalogHandler) Search(c *gin.Context) {
	response, err := h.service.Search(c.Request.Context(), c.Query("mode"), c.Query("provider"), c.Query("query"))
	if err != nil {
		catalogHandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, response)
}

func (h *GameCatalogHandler) Import(c *gin.Context) {
	var request dto.CatalogImportRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		catalogHandleError(c, gamecatalog.ErrInvalidInput)
		return
	}
	key := c.GetHeader("Idempotency-Key")
	if key == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{Code: "IDEMPOTENCY_KEY_REQUIRED", Message: "导入需要 Idempotency-Key。"})
		return
	}
	response, status, err := h.service.Import(c.Request.Context(), request, key)
	if err != nil {
		catalogHandleError(c, err)
		return
	}
	c.JSON(status, response)
}

func (h *GameCatalogHandler) List(c *gin.Context) {
	page, pageSize, valid := catalogPage(c)
	if !valid {
		catalogHandleError(c, gamecatalog.ErrInvalidInput)
		return
	}
	response, err := h.service.List(c.Request.Context(), c.Query("mode"), c.Query("query"), page, pageSize)
	if err != nil {
		catalogHandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, response)
}

func (h *GameCatalogHandler) Game(c *gin.Context) {
	response, err := h.service.Game(c.Request.Context(), c.Query("mode"), c.Param("id"))
	if err != nil {
		catalogHandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, response)
}

func (h *GameCatalogHandler) UpdateFields(c *gin.Context) {
	var request dto.CatalogFieldPatchRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		catalogHandleError(c, gamecatalog.ErrInvalidInput)
		return
	}
	response, err := h.service.UpdateFields(c.Request.Context(), c.Param("id"), request)
	if err != nil {
		catalogHandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, response)
}

func (h *GameCatalogHandler) UpdateLink(c *gin.Context) {
	var request dto.CatalogLinkUpdateRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		catalogHandleError(c, gamecatalog.ErrInvalidInput)
		return
	}
	response, err := h.service.UpdateLink(c.Request.Context(), c.Param("id"), c.Param("provider"), request)
	if err != nil {
		catalogHandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, response)
}

func (h *GameCatalogHandler) CreateSyncJob(c *gin.Context) {
	var request dto.CatalogSyncJobRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		catalogHandleError(c, gamecatalog.ErrInvalidInput)
		return
	}
	key := c.GetHeader("Idempotency-Key")
	if key == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{Code: "IDEMPOTENCY_KEY_REQUIRED", Message: "创建同步任务需要 Idempotency-Key。"})
		return
	}
	response, status, err := h.service.CreateSyncJob(c.Request.Context(), c.Param("id"), request, key)
	if err != nil {
		catalogHandleError(c, err)
		return
	}
	c.JSON(status, response)
}

func (h *GameCatalogHandler) Jobs(c *gin.Context) {
	page, pageSize, valid := catalogPage(c)
	if !valid {
		catalogHandleError(c, gamecatalog.ErrInvalidInput)
		return
	}
	response, err := h.service.Jobs(c.Request.Context(), c.Query("mode"), page, pageSize)
	if err != nil {
		catalogHandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, response)
}

func (h *GameCatalogHandler) Job(c *gin.Context) {
	response, err := h.service.Job(c.Request.Context(), c.Query("mode"), c.Param("job_id"))
	if err != nil {
		catalogHandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, response)
}

func (h *GameCatalogHandler) CancelJob(c *gin.Context) {
	response, err := h.service.CancelJob(c.Request.Context(), c.Query("mode"), c.Param("job_id"))
	if err != nil {
		catalogHandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, response)
}

func catalogPage(c *gin.Context) (int, int, bool) {
	page, pageSize := 1, 20
	var err error
	if value := c.Query("page"); value != "" {
		page, err = strconv.Atoi(value)
		if err != nil {
			return 0, 0, false
		}
	}
	if value := c.Query("page_size"); value != "" {
		pageSize, err = strconv.Atoi(value)
		if err != nil {
			return 0, 0, false
		}
	}
	return page, pageSize, true
}

func catalogHandleError(c *gin.Context, err error) {
	var sourceErr *repo.GameSourceError
	if errors.As(err, &sourceErr) {
		status, code, message := http.StatusBadGateway, "SOURCE_UNAVAILABLE", "来源服务暂时不可用。"
		switch sourceErr.Code {
		case "QUEUE_FULL":
			status, code, message = http.StatusTooManyRequests, "QUEUE_FULL", "同步队列已满。"
		case catalogSourceNotConfiguredCode:
			status, code, message = http.StatusPreconditionFailed, catalogSourceNotConfiguredCode, "此来源尚未配置。"
		case "SOURCE_INVALID_QUERY":
			status, code, message = http.StatusBadRequest, "SOURCE_INVALID_QUERY", "来源查询参数无效。"
		case "SOURCE_RATE_LIMITED":
			status, code, message = http.StatusTooManyRequests, "SOURCE_RATE_LIMITED", "来源请求频率受限。"
		case "SOURCE_AUTH_FAILED":
			code, message = "SOURCE_AUTH_FAILED", "来源身份验证失败，请检查配置。"
		case "SOURCE_INVALID_RESPONSE":
			code, message = "SOURCE_INVALID_RESPONSE", "来源返回了无效数据。"
		}
		if sourceErr.RetryAfter != nil {
			seconds := int(time.Until(*sourceErr.RetryAfter).Seconds())
			if seconds < 0 {
				seconds = 0
			}
			c.Header("Retry-After", strconv.Itoa(seconds))
		}
		c.JSON(status, ErrorResponse{Code: code, Message: message})
		return
	}
	switch {
	case errors.Is(err, gamecatalog.ErrInvalidInput):
		c.JSON(http.StatusBadRequest, ErrorResponse{Code: "INVALID_QUERY", Message: "目录请求参数无效。"})
	case errors.Is(err, gamecatalog.ErrLiveDisabled):
		c.JSON(http.StatusForbidden, ErrorResponse{Code: "LIVE_DISABLED", Message: "Live 游戏数据尚未启用。"})
	case errors.Is(err, gamecatalog.ErrCandidateNotFound):
		c.JSON(http.StatusNotFound, ErrorResponse{Code: "CANDIDATE_NOT_FOUND", Message: "找不到该来源候选。"})
	case errors.Is(err, gamecatalog.ErrGameNotFound):
		c.JSON(http.StatusNotFound, ErrorResponse{Code: "GAME_NOT_FOUND", Message: "游戏不存在。"})
	case errors.Is(err, gamecatalog.ErrJobNotFound):
		c.JSON(http.StatusNotFound, ErrorResponse{Code: "JOB_NOT_FOUND", Message: "同步任务不存在。"})
	case errors.Is(err, gamecatalog.ErrLinkConflict):
		c.JSON(http.StatusConflict, ErrorResponse{Code: "LINK_CONFLICT", Message: "该来源 ID 已关联到其他游戏。"})
	case errors.Is(err, gamecatalog.ErrRevisionConflict):
		c.JSON(http.StatusConflict, ErrorResponse{Code: "REVISION_CONFLICT", Message: "数据已更新，请刷新后重试。"})
	case errors.Is(err, gamecatalog.ErrIdempotencyConflict):
		c.JSON(http.StatusConflict, ErrorResponse{Code: "IDEMPOTENCY_CONFLICT", Message: "此幂等键已用于不同请求。"})
	case errors.Is(err, gamecatalog.ErrSourceNotLinked):
		c.JSON(http.StatusConflict, ErrorResponse{Code: "SOURCE_NOT_LINKED", Message: "请先确认此来源与游戏的关联。"})
	case errors.Is(err, gamecatalog.ErrSourceUnavailable):
		c.JSON(http.StatusPreconditionFailed, ErrorResponse{Code: catalogSourceNotConfiguredCode, Message: "此来源在当前模式下不可用。"})
	default:
		c.JSON(http.StatusServiceUnavailable, ErrorResponse{Code: "STORE_UNAVAILABLE", Message: "游戏目录暂时不可用。"})
	}
}
