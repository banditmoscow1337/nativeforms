# Contributing to nativeForms

Thank you for your interest in contributing to **nativeForms**!

## Design Principles

- **Zero CGo**: All library packages and platform adapters must build with `CGO_ENABLED=0`.
- **Minimal Dependencies**: Keep the root module free of unnecessary external dependencies. Optional GPU backends (such as `vulkan`) live in dedicated submodules.
- **UI Thread Safety**: Document threading requirements clearly; background goroutines must dispatch UI mutations via `Manager.Post` or `App.Post`.

## Development Workflow

1. Fork the repository and create a topic branch from `main`.
2. Keep changes focused and accompanied by unit or regression tests.
3. Run formatting, static analysis, and race tests before opening a pull request:

```bash
# Format all Go files
gofmt -w .

# Verify root module
go vet ./...
go test -race ./...

# Verify vulkan submodule
cd vulkan
go vet ./...
go build ./...
```

4. When touching platform-specific code (`platform/windows`, `platform/darwin`, `platform/linux`), verify cross-compilation:

```bash
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build ./...
CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64 go build ./...
CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 go build ./...
```

## Documentation & Error Conventions

- Every exported type, constructor (`New*`), sentinel error (`Err*`), and public method should have a GoDoc comment starting with the symbol's name.
- Error strings should follow `staticcheck ST1005`: lowercase package prefix (for example, `vulkan: ...`, `font: ...`, `nativeforms: ...`) with no trailing punctuation.
- Avoid direct `log.Printf` calls in library packages; return errors or expose an optional callback hook.

## License

By contributing, you agree that your contributions will be licensed under the [MIT License](LICENSE).
