// Package sourcemap builds a name-to-file index for a modular OpenAPI spec
// rooted at src/root.yaml.
//
// It parses the root file as raw YAML (independent of kin-openapi) and follows
// $ref strings under paths and components.schemas to record which file holds
// each path and each schema. For a bundled single-file spec (no external
// $refs) the resulting maps are empty, signaling "no source annotations".
package sourcemap

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// SourceMap maps OpenAPI names to the source file that defines them.
// Paths are stored as absolute filesystem paths so they are unambiguous.
// Use RelTo to format them for display.
type SourceMap struct {
	rootPath    string
	PathFiles   map[string]string
	SchemaFiles map[string]string
}

// Build parses rootYAMLPath and returns a SourceMap. If the spec is bundled
// (no external $refs under paths or components.schemas), the returned maps
// are empty but the SourceMap is non-nil.
func Build(rootYAMLPath string) (*SourceMap, error) {
	abs, err := filepath.Abs(rootYAMLPath)
	if err != nil {
		return nil, fmt.Errorf("resolve root: %w", err)
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		return nil, fmt.Errorf("read root: %w", err)
	}

	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("parse root: %w", err)
	}

	sm := &SourceMap{
		rootPath:    abs,
		PathFiles:   map[string]string{},
		SchemaFiles: map[string]string{},
	}

	doc := docNode(&root)
	if doc == nil {
		return sm, nil
	}

	rootDir := filepath.Dir(abs)

	if paths := mapValue(doc, "paths"); paths != nil {
		collectRefMap(paths, rootDir, sm.PathFiles)
	}
	if components := mapValue(doc, "components"); components != nil {
		if schemas := mapValue(components, "schemas"); schemas != nil {
			collectRefMap(schemas, rootDir, sm.SchemaFiles)
		}
	}

	return sm, nil
}

// RelTo formats path relative to base for display. Returns the absolute path
// unchanged if Rel fails.
func (m *SourceMap) RelTo(path, base string) string {
	if path == "" {
		return ""
	}
	if rel, err := filepath.Rel(base, path); err == nil {
		return rel
	}
	return path
}

// docNode unwraps the document node produced by yaml.Unmarshal into a node.
func docNode(n *yaml.Node) *yaml.Node {
	if n == nil {
		return nil
	}
	if n.Kind == yaml.DocumentNode && len(n.Content) > 0 {
		return n.Content[0]
	}
	return n
}

// mapValue returns the value node for the given key inside a mapping node.
func mapValue(node *yaml.Node, key string) *yaml.Node {
	if node == nil || node.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		k := node.Content[i]
		v := node.Content[i+1]
		if k.Value == key {
			return v
		}
	}
	return nil
}

// collectRefMap iterates a mapping node where each value is either {$ref: "./file.yaml"}
// or {$ref: "./file.yaml#/Foo"}, and records the resolved absolute file path
// for each key.
func collectRefMap(mapping *yaml.Node, baseDir string, out map[string]string) {
	if mapping == nil || mapping.Kind != yaml.MappingNode {
		return
	}
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		key := mapping.Content[i].Value
		value := mapping.Content[i+1]
		ref := refValue(value)
		if ref == "" {
			continue
		}
		// Drop any fragment.
		if idx := strings.IndexByte(ref, '#'); idx >= 0 {
			ref = ref[:idx]
		}
		if ref == "" {
			continue
		}
		out[key] = filepath.Join(baseDir, ref)
	}
}

// refValue extracts the $ref string from a mapping node, or "" if absent.
func refValue(node *yaml.Node) string {
	if node == nil || node.Kind != yaml.MappingNode {
		return ""
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == "$ref" {
			return node.Content[i+1].Value
		}
	}
	return ""
}
