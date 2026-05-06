// Package discover locates OpenAPI spec files within the Uvio workspace by
// API name.
//
// The restgate project organizes specs under openapi/<api>/v1/, where <api>
// is one of "app", "notify", "management". Each API directory may contain a
// modular src/ tree (preferred) and a bundled openapi.yaml artifact (fallback).
//
// Discovery walks ancestors of cwd, checking at each level for either:
//   - <dir>/openapi/<api>/v1/         (cwd is inside restgate)
//   - <dir>/restgate/openapi/<api>/v1 (cwd is inside the uvio workspace; restgate is a sibling)
package discover

import (
	"fmt"
	"os"
	"path/filepath"
)

// FindAPISpec searches for an OpenAPI spec for the given api name (one of
// "app", "notify", "management"). It prefers src/root.yaml when present,
// otherwise returns openapi.yaml. Walks up from cwd to the filesystem root.
//
// isModular is true when the returned path is src/root.yaml.
func FindAPISpec(api, cwd string) (specPath string, isModular bool, err error) {
	if api == "" {
		return "", false, fmt.Errorf("api name is required")
	}
	abs, err := filepath.Abs(cwd)
	if err != nil {
		return "", false, fmt.Errorf("resolve cwd: %w", err)
	}

	dir := abs
	for {
		for _, base := range []string{
			filepath.Join(dir, "openapi", api, "v1"),
			filepath.Join(dir, "restgate", "openapi", api, "v1"),
		} {
			if info, statErr := os.Stat(base); statErr == nil && info.IsDir() {
				modular := filepath.Join(base, "src", "root.yaml")
				if fileExists(modular) {
					return modular, true, nil
				}
				bundle := filepath.Join(base, "openapi.yaml")
				if fileExists(bundle) {
					return bundle, false, nil
				}
				return "", false, fmt.Errorf("found %s but neither src/root.yaml nor openapi.yaml is present", base)
			}
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}

	return "", false, fmt.Errorf("could not locate openapi/%s/v1 (or restgate/openapi/%s/v1) starting from %s", api, api, abs)
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
