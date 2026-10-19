package localfiles

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"GList/internal/domain/platform"
)

const MaxSize = 8 << 20

type Store struct{ directory string }

func New(directory string) (*Store, error) {
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return nil, fmt.Errorf("create file storage: %w", err)
	}
	if err := os.Chmod(directory, 0o700); err != nil { //nolint:gosec // the storage directory intentionally excludes group and world access
		return nil, fmt.Errorf("secure file storage: %w", err)
	}
	return &Store{directory: directory}, nil
}

func (s *Store) List(ctx context.Context) ([]platform.File, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(s.directory)
	if err != nil {
		return nil, fmt.Errorf("read file storage: %w", err)
	}
	items := make([]platform.File, 0, len(entries))
	for _, entry := range entries {
		if err = ctx.Err(); err != nil {
			return nil, err
		}
		if !entry.Type().IsRegular() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		item, parseErr := metadata(entry)
		if parseErr != nil {
			return nil, parseErr
		}
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].CreatedAt.After(items[j].CreatedAt) })
	return items, nil
}

func metadata(entry os.DirEntry) (platform.File, error) {
	parts := strings.SplitN(entry.Name(), "_", 2)
	if len(parts) != 2 || len(parts[0]) != 32 {
		return platform.File{}, fmt.Errorf("invalid stored file name")
	}
	if _, err := hex.DecodeString(parts[0]); err != nil {
		return platform.File{}, fmt.Errorf("invalid stored file id: %w", err)
	}
	name, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return platform.File{}, fmt.Errorf("decode stored file name: %w", err)
	}
	if !validName(string(name)) {
		return platform.File{}, fmt.Errorf("invalid stored file name")
	}
	info, err := entry.Info()
	if err != nil {
		return platform.File{}, fmt.Errorf("read stored file metadata: %w", err)
	}
	return platform.File{ID: parts[0], Name: string(name), Size: info.Size(), CreatedAt: info.ModTime()}, nil
}

func (s *Store) Upload(ctx context.Context, name string, source io.Reader) (stored platform.File, err error) {
	if contextErr := ctx.Err(); contextErr != nil {
		return platform.File{}, contextErr
	}
	if !validName(name) || source == nil {
		return platform.File{}, fmt.Errorf("%w: invalid file name", platform.ErrInvalidInput)
	}
	buffer := make([]byte, 16)
	if _, randomErr := rand.Read(buffer); randomErr != nil {
		return platform.File{}, fmt.Errorf("create file id: %w", randomErr)
	}
	id := hex.EncodeToString(buffer)
	fileName := id + "_" + base64.RawURLEncoding.EncodeToString([]byte(name))
	temporary, err := os.CreateTemp(s.directory, ".upload-")
	if err != nil {
		return platform.File{}, fmt.Errorf("create upload: %w", err)
	}
	defer func() {
		if removeErr := os.Remove(temporary.Name()); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
			err = errors.Join(err, fmt.Errorf("remove unfinished upload: %w", removeErr))
		}
	}()
	if err = temporary.Chmod(0o600); err != nil {
		return platform.File{}, errors.Join(err, temporary.Close())
	}
	size, copyErr := io.Copy(temporary, io.LimitReader(contextReader{ctx: ctx, reader: source}, MaxSize+1))
	if copyErr != nil || size > MaxSize {
		if size > MaxSize {
			copyErr = fmt.Errorf("%w: file exceeds 8 MiB", platform.ErrInvalidInput)
		}
		return platform.File{}, errors.Join(copyErr, temporary.Close())
	}
	if err = temporary.Sync(); err != nil {
		return platform.File{}, errors.Join(err, temporary.Close())
	}
	info, err := temporary.Stat()
	if err != nil {
		return platform.File{}, errors.Join(fmt.Errorf("read uploaded file metadata: %w", err), temporary.Close())
	}
	if err = temporary.Close(); err != nil {
		return platform.File{}, err
	}
	if err = ctx.Err(); err != nil {
		return platform.File{}, err
	}
	if err = os.Rename(temporary.Name(), filepath.Join(s.directory, fileName)); err != nil {
		return platform.File{}, fmt.Errorf("commit upload: %w", err)
	}
	return platform.File{ID: id, Name: name, Size: size, CreatedAt: info.ModTime()}, nil
}

func (s *Store) Open(ctx context.Context, id string) (io.ReadCloser, platform.File, error) {
	if len(id) != 32 {
		return nil, platform.File{}, platform.ErrNotFound
	}
	if _, err := hex.DecodeString(id); err != nil {
		return nil, platform.File{}, platform.ErrNotFound
	}
	files, err := s.List(ctx)
	if err != nil {
		return nil, platform.File{}, err
	}
	for _, item := range files {
		if item.ID != id {
			continue
		}
		name := item.ID + "_" + base64.RawURLEncoding.EncodeToString([]byte(item.Name))
		if !fs.ValidPath(name) {
			return nil, platform.File{}, platform.ErrNotFound
		}
		opened, openErr := os.DirFS(s.directory).Open(name)
		if openErr != nil {
			return nil, platform.File{}, fmt.Errorf("open stored file: %w", openErr)
		}
		return opened, item, nil
	}
	return nil, platform.File{}, platform.ErrNotFound
}

func validName(name string) bool {
	return name != "" && len(name) <= 100 && !strings.ContainsAny(name, "/\\\x00\r\n")
}

type contextReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r contextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.reader.Read(p)
}
