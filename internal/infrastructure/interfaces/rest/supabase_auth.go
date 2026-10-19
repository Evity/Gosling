package rest

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"GList/internal/application/assembler"
	"GList/internal/application/platformauth"
	"GList/internal/domain/platform"
	"github.com/gin-gonic/gin"
)

const sessionCookie = "gosling_supabase_session"

type SupabaseAuthHandler struct {
	service *platformauth.Service
}

func NewSupabaseAuthHandler(service *platformauth.Service) *SupabaseAuthHandler {
	return &SupabaseAuthHandler{service: service}
}

func (h *SupabaseAuthHandler) RegisterRoutes(group *gin.RouterGroup) {
	auth := group.Group("/platform/auth")
	auth.POST("/login", h.login)
	auth.GET("/session", h.getSession)
	auth.POST("/logout", h.logout)
}

func (h *SupabaseAuthHandler) SessionMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) { h.InjectSession(c); c.Next() }
}

func (h *SupabaseAuthHandler) InjectSession(c *gin.Context) {
	id, err := c.Cookie(sessionCookie)
	if err != nil {
		return
	}
	value, ok := h.service.Resolve(id)
	if ok {
		c.Request = c.Request.WithContext(platform.WithAuthSession(c.Request.Context(), platform.AuthSession{Token: value.Token, Mode: value.Mode}))
	}
}

type loginInput struct {
	Mode     platform.Mode `json:"mode"`
	Email    string        `json:"email"`
	Password string        `json:"password"`
}

func (h *SupabaseAuthHandler) login(c *gin.Context) {
	var input loginInput
	if !readJSON(c, &input) {
		writeError(c, http.StatusBadRequest, "INVALID_REQUEST", "invalid request")
		return
	}
	value, err := h.service.Login(c.Request.Context(), platformauth.LoginInput{Mode: input.Mode, Email: input.Email, Password: input.Password})
	if err != nil {
		writeAuthError(c, err)
		return
	}
	setSessionCookie(c, value.ID, value.ExpiresAt, 0)
	c.JSON(http.StatusOK, assembler.AuthSession(value))
}

func (h *SupabaseAuthHandler) getSession(c *gin.Context) {
	id, err := c.Cookie(sessionCookie)
	if err != nil {
		c.JSON(http.StatusOK, assembler.AnonymousAuthSession())
		return
	}
	s, ok := h.service.Resolve(id)
	if !ok {
		c.JSON(http.StatusOK, assembler.AnonymousAuthSession())
		return
	}
	c.JSON(http.StatusOK, assembler.AuthSession(s))
}

func (h *SupabaseAuthHandler) logout(c *gin.Context) {
	id, err := c.Cookie(sessionCookie)
	if err != nil {
		id = ""
	}
	err = h.service.Logout(c.Request.Context(), id)
	setSessionCookie(c, "", time.Time{}, -1)
	if err != nil {
		writeError(c, http.StatusBadGateway, "REMOTE_LOGOUT_FAILED", "remote logout failed")
		return
	}
	c.JSON(http.StatusOK, assembler.AnonymousAuthSession())
}
func readJSON(c *gin.Context, target any) bool {
	if c.Request.ContentLength > 64<<10 {
		return false
	}
	if !strings.HasPrefix(c.GetHeader("Content-Type"), "application/json") {
		return false
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return false
	}
	var trailing any
	return errors.Is(decoder.Decode(&trailing), io.EOF)
}
func writeAuthError(c *gin.Context, err error) {
	if errors.Is(err, platform.ErrInvalidInput) {
		writeError(c, http.StatusBadRequest, "INVALID_REQUEST", "invalid request")
		return
	}
	if errors.Is(err, platform.ErrLiveDisabled) {
		writeError(c, http.StatusForbidden, "LIVE_DISABLED", "live requests disabled")
		return
	}
	if errors.Is(err, platformauth.ErrInvalidCredentials) {
		writeError(c, http.StatusUnauthorized, "INVALID_CREDENTIALS", "invalid demo credentials")
		return
	}
	status := http.StatusBadGateway
	if errors.Is(err, platform.ErrUnauthorized) {
		status = http.StatusUnauthorized
	}
	if errors.Is(err, platform.ErrNotConfigured) {
		status = http.StatusServiceUnavailable
	}
	if errors.Is(err, platformauth.ErrSessionIDUnavailable) || errors.Is(err, platformauth.ErrSessionCapacity) {
		status = http.StatusServiceUnavailable
	}
	if errors.Is(err, platformauth.ErrSessionIDUnavailable) {
		writeError(c, status, "SESSION_ID_UNAVAILABLE", "session unavailable")
		return
	}
	if errors.Is(err, platformauth.ErrSessionCapacity) {
		writeError(c, status, "SESSION_CAPACITY_REACHED", "session capacity reached")
		return
	}
	writeError(c, status, "AUTHENTICATION_FAILED", "authentication failed")
}

func writeError(c *gin.Context, status int, code, message string) {
	c.JSON(status, gin.H{platformErrorCodeKey: code, platformErrorMessageKey: message})
}

func setSessionCookie(c *gin.Context, value string, expires time.Time, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{Name: sessionCookie, Value: value, Path: "/", MaxAge: maxAge, HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: c.Request.TLS != nil, Expires: expires}) //nolint:gosec // Secure is enabled for HTTPS requests; loopback HTTP is an explicit local-only mode.
}
