# Contributing to ctxproxy

Thank you for your interest in contributing to `ctxproxy`!

## Development Setup
- Go 1.22+ (tested with Go 1.26)
- Run tests:
  ```bash
  go test -race ./...
  go vet ./...
  ```
- Run benchmarks:
  ```bash
  go test -bench=. -benchmem ./internal/optimizer
  ```

## Guidelines
- Keep dependencies minimal (standard library only unless there is a strong reason).
- Add regression tests for every bug fix or edge case.
- Do not log sensitive headers (`Authorization`, `x-api-key`) or full request payloads by default.
- Ensure `gofmt` is clean before opening a PR.
