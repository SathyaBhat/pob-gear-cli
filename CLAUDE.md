# CLAUDE.md — pobb-gear

`pobb-gear` is a Go CLI tool that decodes a [Path of Building Community](https://github.com/PathOfBuildingCommunity/PathOfBuilding) share code (URL-safe base64 + zlib-compressed XML) and prints the build's equipped gear as a plain-text table.

- **Language:** Go 1.21+
- **Module:** `github.com/sathyabhat/pobb-gear`
---

## Build, Lint, and Test Commands

Prefer `make` targets over raw `go` commands.

```bash
make build          # compiles to ./bin/pobb-gear
make test           # go test ./... -count=1
make vet            # go vet ./...
make fmt            # gofmt -w .
make lint           # golangci-lint run ./... (requires golangci-lint)
make clean          # removes ./bin/ and coverage.out
```

Always run `make vet` and `make fmt` before committing.

**Single test:**
```bash
go test -run TestFunctionName ./internal/package/
```

---

## Project Structure

```
.
├── cmd/pobb-gear/main.go        # CLI entry point: flag parsing, wires packages
├── internal/
│   ├── pob/                     # Base64+zlib decoder → Build struct
│   ├── parser/                  # Raw item tooltip text → ParsedItem struct
│   ├── gear/                    # Build → []EquippedItem extractor
│   └── formatter/               # []EquippedItem → plain-text table
├── Makefile
└── go.mod
```

Keep `cmd/pobb-gear/main.go` thin: only flag parsing, input reading, and wiring packages.

---

## Code Style

- Format with `gofmt` (tabs for indentation).
- Standard two-group import block: stdlib first, then internal packages (separated by blank line).
- No relative imports; always use the full module path.
- No generics.

### Naming

| Element | Convention |
|---|---|
| Packages | lowercase single word |
| Exported types/funcs/consts/vars | `PascalCase` |
| Unexported types/funcs/consts/vars | `camelCase` |
| Test functions | `TestSubject_Scenario` |
| Test helpers | `camelCase` |

### Types

- Structs for all data types; no interfaces defined (only `io.Writer` accepted as parameter).
- Typed integers for enum-like constants.
- Value receivers for read-only methods on small structs; pointer receivers for larger/mutating.
- Struct tags for XML unmarshalling (`encoding/xml`).
- Constructor functions return `(*Type, error)`.

### Error Handling

- Always return errors; never panic in `internal/`.
- Wrap errors with context: `fmt.Errorf("operation: %w", err)`
- In `main.go` only: print to `os.Stderr` and call `os.Exit(1)` on fatal errors.

### Testing

- Built-in `testing` package only — no testify or external assertion libraries.
- External test package pattern: `package foo_test`.
- `t.Fatalf` for fatal errors; `t.Errorf` for non-fatal.
- Table-driven tests for multiple input/output variants.
- Test helpers accept `*testing.T` as first argument and call `t.Helper()`.
- Keep test data inline — no large binary fixture files.

### General

- Compile `*regexp.Regexp` at package level with `regexp.MustCompile`.
- Use `strings.EqualFold` for case-insensitive comparisons.
- Use `io.Writer` as output parameter for functions that write formatted output.
