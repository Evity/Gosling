package platform

import (
	"context"
	"io"
	"time"
)

type File struct {
	ID        string
	Name      string
	Size      int64
	CreatedAt time.Time
}

type FileStore interface {
	List(context.Context) ([]File, error)
	Upload(context.Context, string, io.Reader) (File, error)
	Open(context.Context, string) (io.ReadCloser, File, error)
}
