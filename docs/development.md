# Development

Run the standard checks:

```bash
go test ./...
go test -race ./...
go vet ./...
go build .
```

Measure and enforce coverage:

```bash
go test -covermode=atomic -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
scripts/check-coverage.sh coverage.out
```

The required minimum total coverage is 60%, with a target of approximately 80%. Set `COVERAGE_MIN` to override the threshold for a local check. GitHub Actions runs tests, the race detector, vet, build, and coverage validation, then uploads `coverage.out` as a build artifact.

## Locale file tool

The nine interface locale files under `internal/l10n/locales/<locale>/messages.yml` are edited with a dedicated helper so that key order, quoting, escaping, and file formatting stay stable:

```bash
go run ./cmd/localetl add error.new_key 'message text' --locale en-US
go run ./cmd/localetl update error.new_key 'translated text' --locale ru-RU
go run ./cmd/localetl delete error.old_key
go run ./cmd/localetl rename error.old_key error.new_key
go run ./cmd/localetl get error.new_key
go run ./cmd/localetl list
go run ./cmd/localetl missing
go run ./cmd/localetl validate
```

`--locale` accepts one locale code or `all` and defaults to `all`; `--dir` overrides the default locale directory, which is detected from the working directory. With `add --locale all`, locales that already contain the key are reported as `skipped` while missing locales are updated; adding a duplicate to one explicitly selected locale remains an error. Values may contain `\n` for a newline. The `validate` command exits non-zero on YAML syntax errors, incorrect quoting or escaping, duplicate or empty values, and differing key sets between locales; `missing` lists which keys each locale lacks.

See the product plan (`../.tasking/documents/DOC-01MAC8TJ9VF5KXW9BJE899823Z.md`, the linked document of the «История проекта (PLAN)» epic; open it in the TUI documents screen or read it with the `tasking_document_get` MCP tool) for the implementation design, [`.tasking/entities`](../.tasking/entities) for implementation progress, and [AGENTS.md](../AGENTS.md) for contributor and automation guidance.
