package architecture

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func repositoryRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate architecture test")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "../.."))
}

func TestProductionLayersKeepDependenciesPointingInward(t *testing.T) {
	root := repositoryRoot(t)
	layers := []struct {
		directory string
		forbidden []string
		stdlib    bool
	}{
		{"internal/domain", []string{"GList/internal/application", "GList/internal/infrastructure", "GList/internal/app"}, true},
		{"internal/application", []string{"GList/internal/infrastructure", "GList/internal/app"}, false},
	}
	for _, layer := range layers {
		t.Run(layer.directory, func(t *testing.T) {
			err := filepath.WalkDir(filepath.Join(root, layer.directory), func(path string, entry fs.DirEntry, walkErr error) error {
				if walkErr != nil {
					return walkErr
				}
				if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
					return nil
				}
				for _, imported := range fileImports(t, path) {
					for _, forbidden := range layer.forbidden {
						if imported == forbidden || strings.HasPrefix(imported, forbidden+"/") {
							t.Errorf("%s imports outer layer %s", path, imported)
						}
					}
					if layer.stdlib && strings.Contains(strings.Split(imported, "/")[0], ".") {
						t.Errorf("%s imports third-party package %s", path, imported)
					}
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestSupabaseAuthTransportDoesNotImportConcreteInfrastructure(t *testing.T) {
	path := filepath.Join(repositoryRoot(t), "internal/infrastructure/interfaces/rest/supabase_auth.go")
	for _, imported := range fileImports(t, path) {
		if strings.HasPrefix(imported, "GList/internal/infrastructure/") {
			t.Errorf("auth transport must call application use cases, imports %s", imported)
		}
	}
}

func fileImports(t *testing.T, path string) []string {
	t.Helper()
	parsed, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
	if err != nil {
		t.Fatal(err)
	}
	imports := make([]string, len(parsed.Imports))
	for i, spec := range parsed.Imports {
		value, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			t.Fatal(err)
		}
		imports[i] = value
	}
	return imports
}
