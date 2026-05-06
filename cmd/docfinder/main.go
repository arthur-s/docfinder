package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/arthur-s/docfinder/internal/discover"
	"github.com/arthur-s/docfinder/internal/generator"
	"github.com/arthur-s/docfinder/internal/sourcemap"
)

const (
	maxFileSize       = 100 * 1024 * 1024 // 100MB limit
	subcommandList    = "list"
	subcommandSchemas = "schemas"
)

var (
	methodFlag = flag.String("method", "", "HTTP method to filter (GET, POST, PUT, DELETE, PATCH, etc.). If not specified, shows all methods.")
	apiFlag    = flag.String("api", "", "Resolve the spec by API name (app|notify|management). The file argument becomes optional.")
)

// Common HTTP methods for validation
var httpMethods = map[string]bool{
	"GET":     true,
	"POST":    true,
	"PUT":     true,
	"DELETE":  true,
	"PATCH":   true,
	"HEAD":    true,
	"OPTIONS": true,
	"TRACE":   true,
	"CONNECT": true,
}

func main() {
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage:\n")
		fmt.Fprintf(os.Stderr, "  %s [METHOD] <endpoint-path> <openapi-file>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -method METHOD <endpoint-path> <openapi-file>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -api <name> [METHOD] <endpoint-path>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s list <openapi-file>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -api <name> list\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  %s /events/{event_id} openapi.yaml                    # All methods\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s GET /events/{event_id} openapi.yaml                # GET only\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s PUT /events/{event_id} openapi.yaml                # PUT only\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -method DELETE /events/{event_id} openapi.yaml     # DELETE only\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s list openapi.yaml                                  # List all endpoints\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -api app GET /events/{event_id}                    # Auto-discover restgate spec\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -api notify list                                   # Auto-discover and list\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s schemas openapi.yaml                              # List all schemas\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s schemas RegisterUserRequest openapi.yaml          # Show one schema\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -api app schemas RegisterUserRequest              # Auto-discover and show schema\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "\nFlags:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nArguments:\n")
		fmt.Fprintf(os.Stderr, "  METHOD          Optional HTTP method (GET, POST, PUT, DELETE, PATCH, etc.)\n")
		fmt.Fprintf(os.Stderr, "  endpoint-path   API endpoint path to extract documentation for\n")
		fmt.Fprintf(os.Stderr, "  openapi-file    Path to OpenAPI YAML specification file\n")
	}

	flag.Parse()

	args := flag.Args()
	parsed, err := parseArgs(args, *apiFlag, *methodFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n\n", err)
		flag.Usage()
		os.Exit(1)
	}

	switch parsed.subcommand {
	case subcommandList:
		if err := runList(parsed.openapiFile); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case subcommandSchemas:
		if err := runSchemas(parsed.openapiFile, parsed.schemaName); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	default:
		if err := run(parsed.endpointPath, parsed.openapiFile, parsed.method); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	}
}

// parsedArgs is the resolved invocation: which subcommand to run plus the
// arguments needed by that subcommand.
type parsedArgs struct {
	subcommand   string // "" (per-endpoint), subcommandList, subcommandSchemas
	method       string
	endpointPath string
	openapiFile  string
	schemaName   string
}

// parseArgs validates positional args, applies the -api / -method flags, and
// resolves the spec file (auto-discovering it when -api is set and no path is
// given).
func parseArgs(args []string, apiName, methodFlagValue string) (parsedArgs, error) {
	nArgs := len(args)
	out := parsedArgs{}

	if nArgs >= 1 && args[0] == subcommandList {
		out.subcommand = subcommandList
		switch {
		case apiName != "" && nArgs == 1:
			file, err := resolveAPISpec(apiName)
			if err != nil {
				return out, err
			}
			out.openapiFile = file
		case nArgs == 2:
			out.openapiFile = args[1]
		default:
			return out, fmt.Errorf("invalid arguments for list subcommand")
		}
		return out, nil
	}

	if nArgs >= 1 && args[0] == subcommandSchemas {
		out.subcommand = subcommandSchemas
		rest := args[1:]
		if apiName != "" {
			switch len(rest) {
			case 0:
				// list all schemas in discovered spec
			case 1:
				if looksLikeFile(rest[0]) {
					out.openapiFile = rest[0]
				} else {
					out.schemaName = rest[0]
				}
			case 2:
				out.schemaName = rest[0]
				out.openapiFile = rest[1]
			default:
				return out, fmt.Errorf("invalid arguments for schemas subcommand")
			}
			if out.openapiFile == "" {
				file, err := resolveAPISpec(apiName)
				if err != nil {
					return out, err
				}
				out.openapiFile = file
			}
		} else {
			switch len(rest) {
			case 1:
				out.openapiFile = rest[0]
			case 2:
				out.schemaName = rest[0]
				out.openapiFile = rest[1]
			default:
				return out, fmt.Errorf("invalid arguments for schemas subcommand")
			}
		}
		return out, nil
	}

	if apiName != "" {
		switch {
		case nArgs == 1:
			out.endpointPath = args[0]
		case nArgs == 2 && isHTTPMethod(args[0]):
			out.method = args[0]
			out.endpointPath = args[1]
		case nArgs == 2:
			out.endpointPath = args[0]
			out.openapiFile = args[1]
		case nArgs == 3 && isHTTPMethod(args[0]):
			out.method = args[0]
			out.endpointPath = args[1]
			out.openapiFile = args[2]
		default:
			return out, fmt.Errorf("invalid arguments")
		}
		if out.openapiFile == "" {
			file, err := resolveAPISpec(apiName)
			if err != nil {
				return out, err
			}
			out.openapiFile = file
		}
	} else {
		switch {
		case nArgs == 3 && isHTTPMethod(args[0]):
			out.method = args[0]
			out.endpointPath = args[1]
			out.openapiFile = args[2]
		case nArgs == 2:
			out.endpointPath = args[0]
			out.openapiFile = args[1]
		default:
			return out, fmt.Errorf("invalid arguments")
		}
	}

	if methodFlagValue != "" {
		out.method = methodFlagValue
	}
	return out, nil
}

// looksLikeFile distinguishes `schemas <Name>` from `schemas <file>` when -api
// is set. Schemas are PascalCase identifiers; file paths end in .yaml/.yml/.json.
func looksLikeFile(s string) bool {
	lower := strings.ToLower(s)
	return strings.HasSuffix(lower, ".yaml") || strings.HasSuffix(lower, ".yml") || strings.HasSuffix(lower, ".json")
}

// resolveAPISpec wraps discover.FindAPISpec with cwd lookup. The modular flag
// is intentionally discarded here; later stages will surface it for source
// annotations.
func resolveAPISpec(apiName string) (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("getwd: %w", err)
	}
	path, _, err := discover.FindAPISpec(apiName, cwd)
	return path, err
}

// isHTTPMethod checks if a string is a valid HTTP method
func isHTTPMethod(s string) bool {
	return httpMethods[strings.ToUpper(s)]
}

func runList(openapiFile string) error {
	if err := validateInputFile(openapiFile); err != nil {
		return err
	}

	doc, err := loadOpenAPISpec(openapiFile)
	if err != nil {
		return err
	}

	gen := generator.NewWithSourceMap(doc, buildSourceMap(openapiFile))
	endpoints := gen.ListEndpoints()

	if len(endpoints) == 0 {
		return fmt.Errorf("no endpoints found in %s", openapiFile)
	}

	fmt.Print(generator.FormatEndpointList(endpoints))
	return nil
}

func runSchemas(openapiFile, schemaName string) error {
	if err := validateInputFile(openapiFile); err != nil {
		return err
	}
	doc, err := loadOpenAPISpec(openapiFile)
	if err != nil {
		return err
	}
	gen := generator.NewWithSourceMap(doc, buildSourceMap(openapiFile))

	if schemaName != "" {
		md, err := gen.FormatSchemaByName(schemaName)
		if err != nil {
			return err
		}
		fmt.Print(md)
		return nil
	}

	items := gen.ListSchemas()
	if len(items) == 0 {
		return fmt.Errorf("no schemas found in %s", openapiFile)
	}
	fmt.Print(generator.FormatSchemaList(items))
	return nil
}

// buildSourceMap attempts to build a source map for the given spec. It returns
// nil for bundled specs, missing files, or parse errors — annotations are best
// effort and never block the main flow.
func buildSourceMap(specPath string) *sourcemap.SourceMap {
	sm, err := sourcemap.Build(specPath)
	if err != nil {
		return nil
	}
	if len(sm.PathFiles) == 0 && len(sm.SchemaFiles) == 0 {
		return nil
	}
	return sm
}

func run(endpointPath, openapiFile, method string) error {
	// Validate input file
	if err := validateInputFile(openapiFile); err != nil {
		return err
	}

	// Load OpenAPI specification
	doc, err := loadOpenAPISpec(openapiFile)
	if err != nil {
		return err
	}

	// Normalize the endpoint path (add leading slash if missing)
	endpointPath = normalizeEndpointPath(endpointPath)

	// Find the path item
	pathItem, err := findPathItem(doc, endpointPath)
	if err != nil {
		return err
	}

	// Normalize method (convert to uppercase for comparison with OpenAPI operations)
	method = strings.ToUpper(strings.TrimSpace(method))

	// Validate method if specified
	if method != "" {
		if err := validateMethod(pathItem, method); err != nil {
			return err
		}
	}

	// Generate markdown documentation
	gen := generator.NewWithSourceMap(doc, buildSourceMap(openapiFile))
	markdown := gen.GenerateMarkdown(endpointPath, pathItem, method)
	fmt.Print(markdown)

	return nil
}

// validateMethod checks if the specified HTTP method exists for the path item.
func validateMethod(pathItem *openapi3.PathItem, method string) error {
	operations := pathItem.Operations()

	// The operations map keys are already lowercase
	if operations[method] == nil {
		// Build a list of available methods (sorted for consistency)
		var available []string
		for m := range operations {
			available = append(available, m)
		}
		return fmt.Errorf("method '%s' not found for this endpoint. Available methods: %s",
			method, strings.Join(available, ", "))
	}
	return nil
}

// validateInputFile validates that the input file exists and is reasonable.
func validateInputFile(filePath string) error {
	info, err := os.Stat(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("file does not exist: %s", filePath)
		}
		return fmt.Errorf("failed to stat file: %w", err)
	}

	if info.IsDir() {
		return fmt.Errorf("path is a directory, not a file: %s", filePath)
	}

	if info.Size() > maxFileSize {
		return fmt.Errorf("file too large: %d bytes (max %d)", info.Size(), maxFileSize)
	}

	// Check file extension
	ext := strings.ToLower(filepath.Ext(filePath))
	if ext != ".yaml" && ext != ".yml" && ext != ".json" {
		return fmt.Errorf("unsupported file extension: %s (expected .yaml, .yml, or .json)", ext)
	}

	return nil
}

// loadOpenAPISpec loads and parses the OpenAPI specification file.
func loadOpenAPISpec(filePath string) (*openapi3.T, error) {
	loader := openapi3.NewLoader()
	loader.IsExternalRefsAllowed = true

	doc, err := loader.LoadFromFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to load OpenAPI file: %w", err)
	}

	if doc == nil {
		return nil, fmt.Errorf("loaded document is nil")
	}

	// Note: We skip validation because some OpenAPI files may have minor
	// spec violations but are still usable. We rely on the structure being
	// present rather than strict spec compliance.

	return doc, nil
}

// normalizeEndpointPath ensures the endpoint path starts with a slash.
func normalizeEndpointPath(path string) string {
	if !strings.HasPrefix(path, "/") {
		return "/" + path
	}
	return path
}

// findPathItem finds the path item for the given endpoint path.
func findPathItem(doc *openapi3.T, endpointPath string) (*openapi3.PathItem, error) {
	if doc.Paths == nil {
		return nil, fmt.Errorf("OpenAPI document has no paths defined")
	}

	pathItem := doc.Paths.Find(endpointPath)
	if pathItem == nil {
		return nil, fmt.Errorf("endpoint not found: %s", endpointPath)
	}

	return pathItem, nil
}
