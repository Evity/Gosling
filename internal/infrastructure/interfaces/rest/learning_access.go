package rest

import (
	"crypto/sha256"
	"crypto/subtle"
	"mime"
	"net"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
)

func LearningAccess(adminToken, appURL string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if adminToken != "" {
			header := c.GetHeader("Authorization")
			provided := strings.TrimPrefix(header, "Bearer ")
			expectedHash, providedHash := sha256.Sum256([]byte(adminToken)), sha256.Sum256([]byte(provided))
			if !strings.HasPrefix(header, "Bearer ") || subtle.ConstantTimeCompare(expectedHash[:], providedHash[:]) != 1 {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{platformErrorCodeKey: "UNAUTHORIZED", platformErrorMessageKey: "Administrator token required"})
				return
			}
		}
		if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
			if origin := c.GetHeader("Origin"); origin != "" && !allowedLearningOrigin(origin, appURL) {
				c.AbortWithStatusJSON(http.StatusForbidden, gin.H{platformErrorCodeKey: "ORIGIN_REJECTED", platformErrorMessageKey: "Request origin is not allowed"})
				return
			}
			media, _, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
			multipartUpload := media == "multipart/form-data" && c.FullPath() == "/api/v1/platform/files"
			emptyDelete := c.Request.Method == http.MethodDelete && c.Request.ContentLength == 0
			if !emptyDelete && (err != nil || (media != learningJSONContentType && !multipartUpload)) {
				c.AbortWithStatusJSON(http.StatusUnsupportedMediaType, gin.H{platformErrorCodeKey: "UNSUPPORTED_MEDIA_TYPE", platformErrorMessageKey: "Use application/json or the file upload endpoint"})
				return
			}
		}
		c.Next()
	}
}

func allowedLearningOrigin(origin, appURL string) bool {
	if origin == strings.TrimRight(appURL, "/") {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil || u.User != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
		return false
	}
	host := u.Hostname()
	ip := net.ParseIP(host)
	return host == "localhost" || (ip != nil && ip.IsLoopback())
}
