# DocFinder

A CLI tool for extracting and formatting documentation for specific API endpoints from OpenAPI 3.x specification files.

## Features

- ✅ **Multi-method support**: Filter by HTTP method (GET, POST, PUT, DELETE, etc.)
- ✅ **Short syntax**: `docfinder GET /books/{id} spec.yaml` (no flags needed!)
- ✅ **Smart detection**: Case-insensitive, auto-recognizes HTTP methods
- ✅ **Clear errors**: Shows available methods when invalid method specified
- ✅ **Comprehensive output**: Schema details, validation constraints, examples

## Installation

```bash
go build -o docfinder cmd/docfinder/main.go
```

## Usage

```bash
# Show all methods
docfinder /books/{book_id} openapi.yaml

# Filter by method (short syntax - recommended)
docfinder GET /books/{book_id} openapi.yaml
docfinder POST /books openapi.yaml
docfinder put /books/{book_id} openapi.yaml        # case-insensitive

# Alternative: use -method flag
docfinder -method DELETE /books/{book_id} openapi.yaml

# Generate docs to files
docfinder GET /books/{book_id} api.yaml > docs/get-book.md
docfinder POST /books api.yaml > docs/create-book.md
```

### Auto-discovery (Uvio workspace)

When working inside the Uvio workspace, pass `-api <name>` to skip the file
argument. The tool walks ancestors of the current directory looking for
`openapi/<api>/v1/` (or `restgate/openapi/<api>/v1/` as a sibling), preferring
the modular `src/root.yaml` layout over the bundled `openapi.yaml`.

```bash
docfinder -api app GET /events/{id}                # auto-discover restgate spec
docfinder -api notify list                          # list all notify endpoints
docfinder -api management POST /companies/register
```

### Schemas

```bash
docfinder schemas openapi.yaml                       # list all schemas (flat)
docfinder schemas RegisterUserRequest openapi.yaml   # render one schema
docfinder -api app schemas                           # list all schemas grouped by source file
docfinder -api app schemas RegisterUserRequest       # render one schema + source path
```

### Source-file annotations

When the input is a modular `src/root.yaml`, output includes a `**Source:**`
line pointing to the file that defines each path or schema. This makes it
easy to jump from "what does this endpoint do" to "what file do I edit".
Bundled `openapi.yaml` files yield no source annotations.

## Command-Line Help

```
Usage:
  docfinder [METHOD] <endpoint-path> <openapi-file>
  docfinder -method METHOD <endpoint-path> <openapi-file>
  docfinder -api <name> [METHOD] <endpoint-path>
  docfinder list <openapi-file>
  docfinder -api <name> list
  docfinder schemas <openapi-file>
  docfinder schemas <SchemaName> <openapi-file>
  docfinder -api <name> schemas [SchemaName]

Flags:
  -api string     Resolve the spec by API name (app|notify|management). The file argument becomes optional.
  -method string  HTTP method to filter. If not specified, shows all methods.
```

## Output Format

Generated markdown includes:
- API metadata (title, version, base URLs)
- HTTP method and endpoint path
- Operation summary, description, and tags
- Parameters (path, query, header) with types and constraints
- Request/response body schemas with examples
- Security requirements
- Deprecation warnings

## Testing

```bash
go test ./...
```

## Contributing

Contributions welcome! Please ensure:
- All tests pass (`go test ./...`)
- Code is formatted with `gofmt`
- New features include tests
- Documentation is updated

## License

MIT
