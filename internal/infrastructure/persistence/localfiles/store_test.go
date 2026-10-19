package localfiles

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"testing"

	"GList/internal/domain/platform"
)

func TestStore_UploadAndOpen_whenRestarted(t *testing.T) {
	directory := t.TempDir()
	store, err := New(directory)
	if err != nil {
		t.Fatal(err)
	}
	directoryInfo, err := os.Stat(directory)
	if err != nil {
		t.Fatal(err)
	}
	if directoryInfo.Mode().Perm() != 0o700 {
		t.Fatalf("directory mode = %o, want 700", directoryInfo.Mode().Perm())
	}
	created, err := store.Upload(context.Background(), "report.txt", strings.NewReader("hello"))
	if err != nil {
		t.Fatal(err)
	}
	restarted, err := New(directory)
	if err != nil {
		t.Fatal(err)
	}
	file, metadata, err := restarted.Open(context.Background(), created.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if closeErr := file.Close(); closeErr != nil {
			t.Errorf("close stored file: %v", closeErr)
		}
	}()
	content, err := io.ReadAll(file)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "hello" || metadata.Name != created.Name || metadata.Size != 5 {
		t.Fatalf("unexpected file: content=%q metadata=%+v", content, metadata)
	}
	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("unexpected stored files: %v", entries)
	}
	fileInfo, err := entries[0].Info()
	if err != nil {
		t.Fatal(err)
	}
	if fileInfo.Mode().Perm() != 0o600 {
		t.Fatalf("unexpected stored file permissions: %v", entries)
	}
}

func TestStore_Upload_whenInputIsInvalid(t *testing.T) {
	store, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		file string
		body io.Reader
	}{
		{name: "nil body", file: "file.txt"},
		{name: "empty name", body: strings.NewReader("x")},
		{name: "path separator", file: "../file.txt", body: strings.NewReader("x")},
		{name: "too long", file: strings.Repeat("a", 101), body: strings.NewReader("x")},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := store.Upload(context.Background(), test.file, test.body)
			if !errors.Is(err, platform.ErrInvalidInput) {
				t.Fatalf("expected invalid input, got %v", err)
			}
		})
	}
}

func TestStore_Upload_whenBodyExceedsLimit(t *testing.T) {
	store, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	_, err = store.Upload(context.Background(), "large.bin", bytes.NewReader(make([]byte, MaxSize+1)))
	if !errors.Is(err, platform.ErrInvalidInput) {
		t.Fatalf("expected invalid input, got %v", err)
	}
	entries, err := os.ReadDir(store.directory)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("unfinished upload remains: %v", entries)
	}
}

func TestStore_Upload_whenContextCanceled(t *testing.T) {
	store, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = store.Upload(ctx, "file.txt", strings.NewReader("x"))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled context, got %v", err)
	}
}

func TestStore_Upload_whenReaderFails(t *testing.T) {
	store, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	readerErr := errors.New("reader failed")
	_, err = store.Upload(context.Background(), "file.txt", failingReader{err: readerErr})
	if !errors.Is(err, readerErr) {
		t.Fatalf("expected reader error, got %v", err)
	}
	entries, err := os.ReadDir(store.directory)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("unfinished upload remains: %v", entries)
	}
}

func TestStore_Open_whenIDIsUnsafe(t *testing.T) {
	store, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"../secret", strings.Repeat("a", 32), strings.Repeat("g", 32)} {
		_, _, err := store.Open(context.Background(), id)
		if !errors.Is(err, platform.ErrNotFound) {
			t.Fatalf("id %q: expected not found, got %v", id, err)
		}
	}
}

type failingReader struct{ err error }

func (r failingReader) Read([]byte) (int, error) { return 0, r.err }
