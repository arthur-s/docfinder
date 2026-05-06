package sourcemap

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestBuild_ModularSpec(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "src/root.yaml"), `openapi: 3.0.3
info:
  title: Test
  version: '1'
paths:
  /events/{id}:
    $ref: './paths/events@{id}.yaml'
  /users:
    $ref: './paths/users.yaml'
components:
  schemas:
    Event:
      $ref: './components/schemas/event.yaml#/Event'
    User:
      $ref: './components/schemas/user.yaml#/User'
`)
	writeFile(t, filepath.Join(root, "src/paths/events@{id}.yaml"), "get: {}\n")
	writeFile(t, filepath.Join(root, "src/paths/users.yaml"), "get: {}\n")
	writeFile(t, filepath.Join(root, "src/components/schemas/event.yaml"), "Event:\n  type: object\n")
	writeFile(t, filepath.Join(root, "src/components/schemas/user.yaml"), "User:\n  type: object\n")

	sm, err := Build(filepath.Join(root, "src/root.yaml"))
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	if got, want := len(sm.PathFiles), 2; got != want {
		t.Errorf("PathFiles count = %d, want %d", got, want)
	}
	if got, want := len(sm.SchemaFiles), 2; got != want {
		t.Errorf("SchemaFiles count = %d, want %d", got, want)
	}
	if !strings.HasSuffix(sm.PathFiles["/events/{id}"], "src/paths/events@{id}.yaml") {
		t.Errorf("path file mismatch: %s", sm.PathFiles["/events/{id}"])
	}
	if !strings.HasSuffix(sm.SchemaFiles["Event"], "src/components/schemas/event.yaml") {
		t.Errorf("schema file mismatch: %s", sm.SchemaFiles["Event"])
	}
}

func TestBuild_BundledSpec(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "openapi.yaml"), `openapi: 3.0.3
info: {title: Test, version: '1'}
paths:
  /events/{id}:
    get:
      summary: x
components:
  schemas:
    Event:
      type: object
`)
	sm, err := Build(filepath.Join(root, "openapi.yaml"))
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if len(sm.PathFiles) != 0 || len(sm.SchemaFiles) != 0 {
		t.Errorf("expected empty maps for bundled spec, got %d paths and %d schemas", len(sm.PathFiles), len(sm.SchemaFiles))
	}
}

func TestRelTo(t *testing.T) {
	sm := &SourceMap{}
	abs := "/foo/bar/baz.yaml"
	if got := sm.RelTo(abs, "/foo"); got != "bar/baz.yaml" {
		t.Errorf("RelTo = %s", got)
	}
	if got := sm.RelTo("", "/foo"); got != "" {
		t.Errorf("RelTo empty = %s", got)
	}
}
