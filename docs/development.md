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

Tests that load or save configuration or XDG state must isolate the filesystem environment, with a backstop against real user configuration writes.

- **Config isolation**: Call `testutil.IsolateConfigEnvironment(t)` to redirect `HOME`, `USERPROFILE`, `XDG_CONFIG_HOME`, `XDG_CONFIG_DIRS`, and `XDG_STATE_HOME` to temporary directories while preserving Go build/module caches; `newTestService` in `internal/service` already calls it.
- **CLI isolation**: Call `testutil.IsolateCLIEnvironment(t)` for the same isolation plus pinned `en-US` locale.
- **Write backstop**: `config.Save`/`config.SaveResource` refuses any `ScopeUser` write that resolves into the real user configuration directory of the test process and fails the test with an explicit error.

## Main-screen caches and hot-path benchmarks

Markdown files stay the source of truth; indexes and render caches are in-memory derivatives.

- **Index state caches**: `query.Index` keeps incremental per-entity `hidden`/`done` state caches refreshed only for affected subtrees, ancestor chains, and transitive dependents (`Apply`, `Remove`, `ApplyExternal`).
- **Service queries**: `Service` exposes cached state queries (`EntityState`, `IsDone`, `IsHidden`, `BlockedBy`) and point lookups (`Selection(id)`, `Refs(ids)`) so the TUI selection step does not clone the full entity map.
- **Rendered Markdown cache**: The TUI caches rendered Markdown in a 128-entry LRU keyed by theme signature, panel width, and content, backed by a mutex-guarded pool of 16 glamour renderers.
- **Built tree cache**: The TUI caches the built tree in `treeCache` keyed by an entity/group/locale/theme fingerprint, and `refresh` still runs `restoreSelection` so Details and Dependencies refresh on external edits.
- **Action hints cache**: Action hints use `HintsFor` keyed by registry generation, icon mode, and availability.

Cache and index results are required to match direct domain computation by equivalence tests; behavior-preserving changes do not touch UX baselines or tapes.

Run the main-screen hot-path benchmarks on the fixture generator (`internal/tui/benchmark_test.go`) with:

```bash
go test ./internal/tui -run '^$' -bench '^(BenchmarkAppSelect|BenchmarkAppSelectScaling|BenchmarkAppRefresh|BenchmarkAppRefreshRebuild|BenchmarkRenderMarkdown|BenchmarkRenderMarkdownUncached)$' -benchtime 1s -count=3 -benchmem
```

`BenchmarkAppSelect` and `BenchmarkAppSelectScaling` measure a repeated selection (`Select`) with Markdown details; `BenchmarkAppRefresh` measures the cached `refresh` path while `BenchmarkAppRefreshRebuild` drops `treeCache` every iteration to measure a full tree rebuild; `BenchmarkRenderMarkdown` measures cache hits and `BenchmarkRenderMarkdownUncached` the renderer-pool miss path. When comparing before/after numbers, run both revisions on the same machine with identical `-benchtime` and `-count` and compare medians.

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

## Embedded business logic (lisp)

Domain rules can be expressed in lisp sources executed by the embedded zygomys interpreter. Go code stays the host: it registers primitives, loads the layered sources, calls hook functions, and falls back to the built-in Go rule when a hook is not defined. The full rationale and interpreter choice live in section 11 of the product plan.

Sources load in three layers with deterministic merge rules, where later layers override earlier definitions by name.

- **Layers**: Built-in sources are embedded in the binary (`internal/logic/builtin/*.lisp`), the personal layer lives in `$XDG_CONFIG_HOME/tasking/logic`, and the project layer lives in `.tasking/logic`.
- **Initial load diagnostics**: `logic.LoadWithDiagnostics` skips broken sources and reports `LoadIssue{Layer, File, Position, Message}` so a broken upper layer never breaks lower layers on the initial load.
- **Reloads**: `logic.Reloader` serializes reloads and atomically publishes a clean build; a failed later build refreshes only the issues and keeps the previous engine and loaded sources active until a fixed source reload succeeds.

Host contract (stable API):

- Primitives registered with `Engine.Register(name, fn)` are camelCase (hyphens tokenize as the minus operator). `logic.RegisterEntityPrimitives(engine, map[string]logic.HostEntity)` exposes the read-only entity snapshot: `entityExists`, `entityKind`, `entityParent`, `entityDeleted`, `entityCompleted`, `entityDependsOn`, `entityChildren`.
- Values cross the boundary as the opaque `logic.Value` with constructors and accessors `Int`/`Str`/`Bool`/`Strings` and `StringForm`; list values read back with `Strings()`.
- Hook functions follow the `<domain>Rule` naming (for example `readinessRule(id)`); the host checks `Engine.HasFunction(name)` and applies the built-in Go rule when the hook is absent, so behavior never depends on whether a layer overrides the rule.
- Errors surface as `*logic.Error{Message, Position}`: runtime errors carry the call position from the interpreter stack trace, syntax errors carry the line number in the message.

Evaluations are bounded by `logic.Limits` (timeout, steps, call depth, heap growth; defaults in `logic.DefaultLimits`, configuration keys under `logic.limits`). `Load`, `Eval`, and `Call` are serialized per engine — the embedded interpreter is not safe for concurrent use. A breached limit fails the evaluation with a typed `*logic.LimitError` and taints the engine: every further operation fails fast until the layers are reloaded into a fresh engine. Step counting observes function invocations; tail calls optimized into jumps only stop at the timeout.

Dialect notes for writing sources: comments are `//` or `/* */` (not `;`), conditions use `(cond test then ... default)` — there is no `if`, quoting is `(quote x)` (no `'` shorthand), macros use `defmac` with syntax-quote `^` and unquote `~`.
