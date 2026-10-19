package app

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestFrontendEntryDoesNotReuseStaleHTML(t *testing.T) {
	working := t.TempDir()
	t.Chdir(working)
	directory := filepath.Join(working, "web", "frontend", "dist")
	if err := os.MkdirAll(directory, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, "index.html"), []byte("<html>current build</html>"), 0o600); err != nil {
		t.Fatal(err)
	}
	router := learningRouter(t, filepath.Join(working, "data"), "")
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("If-Modified-Since", "Wed, 01 Jan 2031 00:00:00 GMT")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != 200 || response.Header().Get("Cache-Control") != "no-store" || response.Body.String() != "<html>current build</html>" {
		t.Fatalf("status=%d cache=%q body=%s", response.Code, response.Header().Get("Cache-Control"), response.Body)
	}
}
