package platformfiles

import (
	"bytes"
	"context"
	"io"
	"testing"

	"GList/internal/domain/platform"
)

func TestService_Upload_whenNameIsValid(t *testing.T) {
	store := &fileStoreFake{}
	service := New(store)
	created, err := service.Upload(context.Background(), "  report.txt ", bytes.NewReader([]byte("data")))
	if err != nil {
		t.Fatal(err)
	}
	if created.Name != "report.txt" || store.name != "report.txt" || store.body != "data" {
		t.Fatalf("unexpected upload: created=%+v name=%q body=%q", created, store.name, store.body)
	}
}

func TestService_Upload_whenBoundaryInputIsInvalid(t *testing.T) {
	store := &fileStoreFake{}
	service := New(store)
	for _, test := range []struct {
		name string
		body io.Reader
	}{
		{name: ""},
		{name: "../report.txt", body: bytes.NewReader([]byte("data"))},
		{name: "report.txt", body: nil},
	} {
		_, err := service.Upload(context.Background(), test.name, test.body)
		if err == nil {
			t.Fatalf("input name %q unexpectedly succeeded", test.name)
		}
	}
	if store.called {
		t.Fatal("invalid upload reached the store")
	}
}

type fileStoreFake struct {
	called bool
	name   string
	body   string
}

func (f *fileStoreFake) List(context.Context) ([]platform.File, error) { return nil, nil }

func (f *fileStoreFake) Upload(_ context.Context, name string, body io.Reader) (platform.File, error) {
	f.called = true
	f.name = name
	content, err := io.ReadAll(body)
	if err != nil {
		return platform.File{}, err
	}
	f.body = string(content)
	return platform.File{Name: name}, nil
}

func (f *fileStoreFake) Open(context.Context, string) (io.ReadCloser, platform.File, error) {
	return nil, platform.File{}, nil
}
