# Contributing to Gitmetry

Thanks for your interest in improving Gitmetry! This project is open-source and
welcomes contributions of all kinds: bug reports, feature requests, documentation
fixes, and pull requests.

## Code of Conduct

Be respectful and constructive. Harassment or discriminatory behavior is not
tolerated.

## Getting Started

1. **Fork** the repository and clone your fork.
2. Make sure you have **Go 1.26+** and **Git** installed.
3. Build and run the tests:

   ```bash
   go build ./...
   go test ./...
   go vet ./...
   ```

## Development Workflow

```bash
# Build a local binary
go build -o gitmetry ./cmd/gitmetry

# Run all checks
go test ./...
go vet ./...

# Format code
gofmt -w .
```

## Project Layout

| Path | Responsibility |
| --- | --- |
| `cmd/gitmetry` | CLI entry point, command dispatch, interactive menu |
| `internal/config` | Token and output configuration (`.env`) |
| `internal/github` | GitHub REST client (stdlib `net/http`) |
| `internal/git` | Clone, history, and activity analysis (git CLI) |
| `internal/analyzer` | Source LOC, extensions, exclusions |
| `internal/metrics` | Collector, aggregator, models |
| `internal/exporter` | CSV and JSON writers |
| `internal/ui` | Interactive menu (promptui), prompts |

## Coding Guidelines

- Use idiomatic Go and `gofmt`.
- Keep functions focused and document exported identifiers.
- Pass `context.Context` through any cancellable operation.
- Handle errors explicitly; never silently convert a failed metric to zero.
- Add unit tests for new behavior.
- Keep dependencies minimal.

## Commit Messages

Use clear, present-tense messages, for example:

```
feat: add JSON export for profile scans
fix: preserve buffered input between interactive prompts
docs: clarify LOC methodology
```

## Reporting Bugs

Open an issue with:

- Gitmetry version (`gitmetry version`)
- Operating system and terminal
- Steps to reproduce
- Expected vs. actual behavior
- Relevant logs (never include your `GITHUB_TOKEN`)

## Security

Please do **not** open public issues for security vulnerabilities. See
[SECURITY.md](SECURITY.md).

## License

By contributing, you agree that your contributions are licensed under the
[MIT License](LICENSE).
