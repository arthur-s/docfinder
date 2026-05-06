package discover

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

func TestFindAPISpec_PrefersSrcRoot(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "openapi/app/v1/openapi.yaml"), "openapi: 3.0.3\n")
	writeFile(t, filepath.Join(root, "openapi/app/v1/src/root.yaml"), "openapi: 3.0.3\n")

	spec, modular, err := FindAPISpec("app", root)
	if err != nil {
		t.Fatalf("FindAPISpec: %v", err)
	}
	if !modular {
		t.Errorf("expected modular=true, got false")
	}
	if !strings.HasSuffix(spec, "src/root.yaml") {
		t.Errorf("expected src/root.yaml, got %s", spec)
	}
}

func TestFindAPISpec_FallsBackToBundle(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "openapi/notify/v1/openapi.yaml"), "openapi: 3.0.3\n")

	spec, modular, err := FindAPISpec("notify", root)
	if err != nil {
		t.Fatalf("FindAPISpec: %v", err)
	}
	if modular {
		t.Errorf("expected modular=false, got true")
	}
	if !strings.HasSuffix(spec, "openapi.yaml") {
		t.Errorf("expected openapi.yaml, got %s", spec)
	}
}

func TestFindAPISpec_WalksUpFromSubproject(t *testing.T) {
	// Simulate workspace layout with restgate as sibling of uviolk.
	workspace := t.TempDir()
	writeFile(t, filepath.Join(workspace, "restgate/openapi/app/v1/src/root.yaml"), "openapi: 3.0.3\n")
	uviolk := filepath.Join(workspace, "uviolk", "internal", "deep")
	if err := os.MkdirAll(uviolk, 0o755); err != nil {
		t.Fatal(err)
	}

	spec, modular, err := FindAPISpec("app", uviolk)
	if err != nil {
		t.Fatalf("FindAPISpec: %v", err)
	}
	if !modular {
		t.Errorf("expected modular=true")
	}
	if !strings.Contains(spec, filepath.Join("restgate", "openapi", "app", "v1", "src", "root.yaml")) {
		t.Errorf("expected restgate sibling path, got %s", spec)
	}
}

func TestFindAPISpec_NotFound(t *testing.T) {
	root := t.TempDir()
	_, _, err := FindAPISpec("app", root)
	if err == nil {
		t.Errorf("expected error, got nil")
	}
}

func TestFindAPISpec_EmptyAPI(t *testing.T) {
	_, _, err := FindAPISpec("", t.TempDir())
	if err == nil {
		t.Errorf("expected error for empty api, got nil")
	}
}
