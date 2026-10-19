package rest

import (
	"encoding/json"
	"io"
	"net/http"

	"GList/internal/application/dto"
	"GList/internal/application/service"
	"GList/internal/domain/platform"
	"github.com/gin-gonic/gin"
)

type PlatformHandler struct {
	service      *service.PlatformService
	authRequired bool
}

func (h *PlatformHandler) Meta(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"allow_live": h.ServiceAllowsLive(), "auth_required": h.authRequired, "persistence": "json_file", "game_storage": "memory"})
}
func (h *PlatformHandler) ServiceAllowsLive() bool { return h.service.AllowsLive() }

func NewPlatformHandler(s *service.PlatformService, authRequired bool) *PlatformHandler {
	return &PlatformHandler{service: s, authRequired: authRequired}
}
func (h *PlatformHandler) RegisterRoutes(r *gin.RouterGroup) {
	p := r.Group("/platform")
	p.GET("/overview", h.overview)
	p.GET("/integrations", h.integrations)
	p.POST("/integrations/:provider/run", h.run)
	p.GET("/runs", h.runs)
	p.GET("/products", h.products)
	p.POST("/products", h.createProduct)
	p.POST("/import/shopify", h.importShopify)
	p.GET("/orders", h.orders)
	p.POST("/orders", h.createOrder)
	p.POST("/orders/:id/checkout", h.checkout)
	p.POST("/orders/:id/demo-pay", h.demoPay)
	p.POST("/notifications", h.notify)
	p.POST("/ai/summarize", h.summarize)
	p.GET("/webhooks", h.webhooks)
}
func (h *PlatformHandler) RegisterWebhooks(api *gin.Engine) {
	api.POST("/api/v1/platform/webhooks/stripe", h.stripeWebhook)
}

func (h *PlatformHandler) overview(c *gin.Context) {
	v, e := h.service.Overview(c.Request.Context())
	if e != nil {
		writePlatformError(c, e)
		return
	}
	c.JSON(http.StatusOK, v)
}
func (h *PlatformHandler) integrations(c *gin.Context) {
	v, e := h.service.Providers(c.Request.Context())
	if e != nil {
		writePlatformError(c, e)
		return
	}
	c.JSON(http.StatusOK, v)
}
func (h *PlatformHandler) run(c *gin.Context) {
	var req dto.PlatformActionRequest
	if !bindPlatformJSON(c, &req) {
		return
	}
	req.Provider = c.Param("provider")
	v, e := h.service.Run(c.Request.Context(), req)
	if e != nil {
		writePlatformError(c, e)
		return
	}
	c.JSON(http.StatusOK, v)
}
func (h *PlatformHandler) runs(c *gin.Context) {
	v, e := h.service.Executions(c.Request.Context())
	if e != nil {
		writePlatformError(c, e)
		return
	}
	c.JSON(http.StatusOK, v)
}
func (h *PlatformHandler) products(c *gin.Context) {
	v, e := h.service.Products(c.Request.Context())
	if e != nil {
		writePlatformError(c, e)
		return
	}
	c.JSON(http.StatusOK, v)
}
func (h *PlatformHandler) createProduct(c *gin.Context) {
	var req dto.CreatePlatformProductRequest
	if !bindPlatformJSON(c, &req) {
		return
	}
	v, e := h.service.SaveProduct(c.Request.Context(), req)
	if e != nil {
		writePlatformError(c, e)
		return
	}
	c.JSON(http.StatusCreated, v)
}
func (h *PlatformHandler) importShopify(c *gin.Context) {
	var req dto.ImportProductsRequest
	if !bindPlatformJSON(c, &req) {
		return
	}
	v, e := h.service.ImportShopify(c.Request.Context(), req.Mode)
	if e != nil {
		writePlatformError(c, e)
		return
	}
	c.JSON(http.StatusOK, v)
}
func (h *PlatformHandler) orders(c *gin.Context) {
	v, e := h.service.Orders(c.Request.Context())
	if e != nil {
		writePlatformError(c, e)
		return
	}
	c.JSON(http.StatusOK, v)
}
func (h *PlatformHandler) createOrder(c *gin.Context) {
	var req dto.PlatformOrderRequest
	if !bindPlatformJSON(c, &req) {
		return
	}
	v, e := h.service.CreateOrder(c.Request.Context(), req)
	if e != nil {
		writePlatformError(c, e)
		return
	}
	c.JSON(http.StatusCreated, v)
}
func (h *PlatformHandler) checkout(c *gin.Context) {
	v, e := h.service.Checkout(c.Request.Context(), c.Param("id"))
	if e != nil {
		writePlatformError(c, e)
		return
	}
	c.JSON(http.StatusOK, v)
}
func (h *PlatformHandler) demoPay(c *gin.Context) {
	v, e := h.service.DemoPay(c.Request.Context(), c.Param("id"))
	if e != nil {
		writePlatformError(c, e)
		return
	}
	c.JSON(http.StatusOK, v)
}
func (h *PlatformHandler) notify(c *gin.Context) {
	var req dto.NotificationRequest
	if !bindPlatformJSON(c, &req) {
		return
	}
	v, e := h.service.Notify(c.Request.Context(), req)
	if e != nil {
		writePlatformError(c, e)
		return
	}
	c.JSON(http.StatusOK, v)
}
func (h *PlatformHandler) summarize(c *gin.Context) {
	var req dto.SummarizeRequest
	if !bindPlatformJSON(c, &req) {
		return
	}
	v, e := h.service.Summarize(c.Request.Context(), req)
	if e != nil {
		writePlatformError(c, e)
		return
	}
	c.JSON(http.StatusOK, v)
}
func (h *PlatformHandler) webhooks(c *gin.Context) {
	v, e := h.service.Webhooks(c.Request.Context())
	if e != nil {
		writePlatformError(c, e)
		return
	}
	c.JSON(http.StatusOK, v)
}
func (h *PlatformHandler) stripeWebhook(c *gin.Context) {
	body, e := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, 64*1024))
	if e != nil {
		writePlatformError(c, platform.ErrInvalidInput)
		return
	}
	ok, e := h.service.Webhook(c.Request.Context(), body, c.GetHeader("Stripe-Signature"))
	if e != nil {
		writePlatformError(c, e)
		return
	}
	c.JSON(http.StatusOK, gin.H{"accepted": ok})
}

func bindPlatformJSON(c *gin.Context, v interface{}) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64*1024)
	dec := json.NewDecoder(c.Request.Body)
	dec.DisallowUnknownFields()
	if e := dec.Decode(v); e != nil {
		writePlatformError(c, platform.ErrInvalidInput)
		return false
	}
	var extra interface{}
	if e := dec.Decode(&extra); e != io.EOF {
		writePlatformError(c, platform.ErrInvalidInput)
		return false
	}
	return true
}
