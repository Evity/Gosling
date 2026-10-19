package rest

import (
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"

	"github.com/gin-gonic/gin"

	"GList/internal/application/assembler"
	"GList/internal/application/dto"
	"GList/internal/application/platformfiles"
	"GList/internal/domain/platform"
)

type FilesHandler struct{ service *platformfiles.Service }

func NewFilesHandler(service *platformfiles.Service) *FilesHandler {
	return &FilesHandler{service: service}
}

func (h *FilesHandler) RegisterRoutes(api *gin.RouterGroup) {
	api.GET("/platform/files", h.list)
	api.POST("/platform/files", h.upload)
	api.GET("/platform/files/:id", h.download)
}

func fileError(c *gin.Context, err error) {
	status, code, message := http.StatusInternalServerError, "STORAGE_ERROR", "File storage failed"
	switch {
	case errors.Is(err, platform.ErrNotFound):
		status, code, message = http.StatusNotFound, "NOT_FOUND", "File not found"
	case errors.Is(err, platform.ErrInvalidInput):
		status, code, message = http.StatusBadRequest, "INVALID_REQUEST", "Invalid file or file exceeds 8 MiB"
	}
	c.JSON(status, gin.H{platformErrorCodeKey: code, platformErrorMessageKey: message})
}

func (h *FilesHandler) list(c *gin.Context) {
	files, err := h.service.List(c.Request.Context())
	if err != nil {
		fileError(c, err)
		return
	}
	items := make([]dto.FileDTO, 0, len(files))
	for _, file := range files {
		items = append(items, assembler.FileDTO(file))
	}
	c.JSON(http.StatusOK, items)
}

func (h *FilesHandler) upload(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, (8<<20)+(64<<10))
	fileHeader, err := c.FormFile("file")
	if err != nil {
		fileError(c, platform.ErrInvalidInput)
		return
	}
	if c.Request.MultipartForm != nil {
		defer func() {
			if cleanupErr := c.Request.MultipartForm.RemoveAll(); cleanupErr != nil {
				slog.ErrorContext(c.Request.Context(), "clean multipart upload", "error", cleanupErr)
			}
		}()
	}
	file, err := fileHeader.Open()
	if err != nil {
		fileError(c, err)
		return
	}
	stored, err := h.service.Upload(c.Request.Context(), fileHeader.Filename, file)
	err = errors.Join(err, file.Close())
	if err != nil {
		fileError(c, err)
		return
	}
	c.JSON(http.StatusCreated, assembler.FileDTO(stored))
}

func (h *FilesHandler) download(c *gin.Context) {
	file, metadata, err := h.service.Open(c.Request.Context(), c.Param("id"))
	if err != nil {
		fileError(c, err)
		return
	}
	defer func() {
		if closeErr := file.Close(); closeErr != nil {
			slog.ErrorContext(c.Request.Context(), "close file download", "error", closeErr)
		}
	}()
	c.Header("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": metadata.Name}))
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Type", "application/octet-stream")
	c.Status(http.StatusOK)
	if _, err = io.Copy(c.Writer, file); err != nil {
		slog.ErrorContext(c.Request.Context(), "download file", "error", err)
	}
}
