package platformfiles

import (
	"context"
	"fmt"
	"io"
	"strings"

	"GList/internal/domain/platform"
)

type Service struct{ store platform.FileStore }

func New(store platform.FileStore) *Service { return &Service{store: store} }

func (s *Service) List(ctx context.Context) ([]platform.File, error) {
	return s.store.List(ctx)
}

func (s *Service) Upload(ctx context.Context, name string, body io.Reader) (platform.File, error) {
	name = strings.TrimSpace(name)
	if len(name) == 0 || len(name) > 100 || strings.ContainsAny(name, "/\\\x00\r\n") || body == nil {
		return platform.File{}, fmt.Errorf("%w: invalid file name", platform.ErrInvalidInput)
	}
	return s.store.Upload(ctx, name, body)
}

func (s *Service) Open(ctx context.Context, id string) (io.ReadCloser, platform.File, error) {
	return s.store.Open(ctx, id)
}
