# AGENTS.md

## Project overview

Tasking is a terminal-native operational project management tool written in Go. Epics, stories, tasks, subtasks, and bugs belong to the project and are stored alongside its source code in `.tasking`.

Read the product plan for requirements and the agreed implementation design before changing behavior or architecture. The plan lives in Tasking itself: the linked document `DOC-01MAC8TJ9VF5KXW9BJE899823Z` under the epic «История проекта (PLAN)» (`.tasking/documents/DOC-01MAC8TJ9VF5KXW9BJE899823Z.md`), readable in the TUI documents screen and through the `tasking_document_get` MCP tool.

## Core principles

- Keep project data in human-readable Markdown files with structured front matter.
- Treat Markdown files as the source of truth; indexes are derived and rebuildable.
- Keep entity IDs stable across renames and moves.
- Route TUI, MCP, and ACP operations through the same application service.
- Enforce hierarchy, dependency, cycle-detection, completion, and readiness rules in the domain layer.
- Use soft deletion only. Do not add physical deletion or purge operations.
- Keep writes atomic and protect shared storage against concurrent writers.
- Do not store credentials or tokens in project configuration.

## Configuration

Apply configuration in this order, from lowest to highest priority:

1. Built-in defaults.
2. System XDG configuration.
3. User XDG configuration.
4. Project `.tasking/config.yaml` overrides.
5. Command-line flags.
6. Temporary session changes.

Keep session state in the XDG state directory. Project entities and project configuration must remain suitable for version control. Built-in and custom themes are managed by `internal/theme`; load custom `tasking/themes/*.yaml` and `*.yml` files using the same XDG system-to-user priority as configuration.

## Interfaces

- Build the TUI with `tcell`, `tview`, and `tvxwidgets`.
- Apply the selected `tview.Styles` before creating widgets and use semantic theme colors for interface accents and highlights.
- Update TUI primitives through the tview UI event loop.
- Reserve stdout exclusively for JSON-RPC in MCP mode; send logs to stderr or a log file.
- Use the official MCP Go SDK and typed input/output schemas for tools.
- Treat Tasking as an ACP client that launches and manages external agents.
- Route agent requests for filesystem or terminal access through explicit permission handling.

## Code organization

Follow the package boundaries defined in the product plan document (see Project overview): domain, storage, query, service, config, theme, TUI, MCP, ACP, and user state. Keep interface-specific code out of domain and storage packages.

Use deterministic serialization and ordering. Preserve stable file diffs by avoiding unrelated rewrites.

## Locale files

Never edit `internal/l10n/locales/<locale>/messages.yml` by hand or with ad-hoc scripts. Use the `localetl` tool, which preserves key order, quoting, and file formatting, and rejects unsafe changes:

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

`--locale` accepts one locale code or `all` and defaults to `all`. A value may contain `\n` for a newline; values with newlines are written in double-quoted style, everything else in single-quoted style. Run `validate` after every change: it rejects YAML syntax errors, incorrect quoting or escaping, duplicate or empty values, and differing key sets between locales. Keys follow `name.sub_name` ASCII identifiers.

## Validation

After code changes, run the applicable standard checks:

```bash
gofmt -w <changed-go-files>
go test ./...
go test -race ./...
go vet ./...
go build .
```

For coverage validation:

```bash
go test -covermode=atomic -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
scripts/check-coverage.sh coverage.out
```

The required minimum total coverage is 60%, with a target of approximately 80%. `COVERAGE_MIN` overrides the local threshold. GitHub Actions runs the full test, race, vet, build, and coverage workflow and uploads the coverage profile. Prioritize domain rules, storage, configuration, search, dependencies, and work selection. Exercise MCP and ACP through real protocol interactions and TUI behavior through `tcell.SimulationScreen` where practical.

## Release builds

Use `scripts/release.sh <version>` from a clean Git working tree. It creates reproducible CGO-disabled binaries for Linux, macOS, and Windows on amd64 and arm64, embeds the version, and writes the license and SHA-256 checksums to `dist/<version>`. Run the release binary's `version` command and `sha256sum -c SHA256SUMS` before publishing artifacts.

## Tasking feedback loop

When working with Tasking through any interface (MCP, CLI, or TUI), record any difficulty caused by Tasking itself as a bug or task in the project's Tasking storage immediately after it occurs. A difficulty is anything that fails, surprises, or forces a workaround: domain rule rejections, stale or missing data, lock contention, races, unusable tool schemas, or documentation gaps. Include what was attempted, the exact error or unexpected behavior, and the blocking impact. Do not silently retry around the problem without creating the record.

Remember the hierarchy rules when filing: bugs must be created as children of tasks (epic → story → task → subtask/bug).

## Task decomposition before execution

When picking the next task to work on through `tasking_pick_work` (or any other work-selection interface), inspect the offered task before starting it. If it looks labor-intensive and can be meaningfully split, do not execute it as-is. Instead:

1. Decompose it into subtasks so that each subtask is small enough to complete in one focused working session.
2. Assign each subtask a priority reflecting its importance and order of execution, and declare dependencies (`depends_on`) between subtasks where later ones require earlier ones.
3. Save the subtasks to Tasking, then re-run the work-selection search so the next piece of work is chosen from the decomposed set.

Only tasks that are genuinely small and atomic may be executed directly without decomposition. When `tasking_decompose_task` decomposes a bug, it creates sibling fix bugs (`kind: bug`) under the same parent task rather than subtasks and completes the source bug with a resolution listing the fix-bug IDs unless `source_result` overrides it.

## Documentation

Update the product plan document in `.tasking` when an agreed architectural decision changes. User-facing documentation lives in the chapter files under `docs`, linked from the table of contents in `README.md`. Keep `README.md` minimal and update the affected chapter file when user-facing commands, configuration, or capabilities change. Keep this file aligned with the actual development workflow.

## Interface demo GIF

Recordings are maintained from tape scripts and embedded in the documentation:

- **Demo and thematic tapes:** README.md embeds a recorded interface demo (`docs/images/demo.gif`) generated with vhs from the tape script `docs/images/demo.tape`. The demo is the minimal first impression; focused flows live in thematic recordings. Each `docs/images/<name>.tape` produces `docs/images/<name>.gif` and is embedded in the matching `docs` chapter: `navigation.gif` in `docs/keyboard-controls.md`, `settings.gif` in `docs/configuration.md`, `entity-lifecycle.gif`, `regression-plans.gif`, and `ux-resources.gif` in `docs/features.md`, and `logic.gif` in `docs/business-logic.md`.
- **Tooling and environment:** Recordings use vhs v2 (`go install charm.land/vhs/v2@latest`), which runs its own terminal emulator and needs no ttyd or browser; ffmpeg is required only for output encoding. Every tape must run `unset NO_COLOR` in its `Hide` block, because vhs passes its environment into the recorded shell and `NO_COLOR` disables tcell colors. Every tape must also start `tasking` from `PATH`, built beforehand with `mkdir -p ~/bin && go build -o ~/bin/tasking .`.
- **Updating recordings:** When a change alters the user interface (layout, key bindings, labels, forms, or themes), update the affected `*.tape` files — demo plus every thematic recording that shows the changed screens — and re-record their GIFs with `vhs <file>.tape`. Verify the recordings, including an objective colored-pixel check of TUI frames rather than eye inspection alone, and keep the references in `README.md` and the `docs` chapter files up to date.
- **Recording guide:** The step-by-step recording guide with tooling prerequisites and known pitfalls is the linked tasking document `DOC-01MACMTC2EVX946GVP2N1EW914` under the epic «Улучшение интерфейса», readable in the TUI documents screen and through the `tasking_document_get` MCP tool.

## UX baselines

UX baselines in `.tasking/ux/baselines` are reference reports that `tasking_ux_replay` and `tasking_ux_compare` replay and diff against the current TUI to detect regressions. An outdated baseline turns compare into a source of false diffs instead of a regression detector.

- **Canonical locale:** Record baselines in the canonical `en-US` locale. UX sessions pin the locale through the `tasking_ux_start` `locale` input or the scenario `locale` field (default `en-US`), and the locale is stored in the report. Replays reuse the locale of their source report, so the server process locale does not leak into comparisons.
- **Deterministic configuration:** UX sessions (start, replay, and TUI smoke runs) start from a deterministic configuration base — `config.Default()` with `nerdfont: never` and pinned locale — instead of the server or host user configuration. Scenarios needing another starting theme or Nerd Font icons declare it in `fixture.configuration` or select it through actions.
- **Isolated group store:** UX sessions also use an isolated epic-group store inside their temporary root, so operator XDG groups never leak into UX trees or baselines.
- **Updating baselines:** When a change alters observable TUI behavior (layout, key bindings, labels, forms, themes, or screen flows), re-run the affected scenarios and update their baselines through `tasking_ux_save_baseline` from a fresh finished run; never edit baseline files by hand. Refactoring and other behavior-preserving changes do not touch baselines. Only the scenarios affected by the change need updates, not the whole set.
- **Baseline maintenance epic:** The baseline maintenance work is tracked in the epic `EPI-01MAP2PCWZ9DB598N2AS5C5YAF` («Актуализация и расширение UX baselines»).
- **Stale MCP server:** A long-running MCP server keeps serving the binary it was started from. Before mass-updating baselines check `tasking_server_info`; when it reports `server_stale`, rebuild the executable used by the harness and restart only the MCP process. Finish any active UX session first. On Linux:

```bash
GOBIN="$(dirname "$(command -v tasking)")" go install .
pid=$(ps -C tasking -o pid=,args= | awk '$3 == "mcp" {print $1; exit}')
if [ -n "$pid" ]; then kill -TERM "$pid"; fi
```

After restarting the MCP process and during replay, handle stale servers and click bindings as follows:

- **Restart and verification:** The next MCP tool call starts the replacement process automatically; restarting the whole harness is unnecessary. Confirm `server_stale=false` through `tasking_server_info` before updating baselines. `tasking_ux_replay` flags a stale server in `warning`, and `tasking_ux_save_baseline` rejects the write unless `allow_stale_server=true` is passed explicitly.
- **Click rebinding:** Recorded click steps store the target control's `control_id` (resolved by hit-testing the click coordinates against the pre-action snapshot) alongside the coordinates. Replay binds the click to the control's current layout position and falls back to the recorded coordinates when the control no longer resolves. Reports recorded before this mechanism rebind coordinate-only clicks through their recorded snapshots, including matching tree row text after layout shifts.
