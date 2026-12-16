# Tasking

Tasking is a terminal-native operational project management tool written in Go. It keeps project planning data next to the source code instead of requiring a separate database or project management service.

## Status

The project is currently at the design and planning stage. The executable is not yet available.

See [design.txt](design.txt) for the original requirements and [PLAN.md](PLAN.md) for the detailed implementation plan.

## Planned features

- A hierarchy of epics, stories, tasks, subtasks, and bugs.
- Many-to-many dependencies with cycle detection and readiness tracking.
- Automatic completion of parent entities when all active children are complete.
- Numeric priorities, with zero representing the highest priority.
- Fuzzy search, filtering, grouping, and deterministic sorting.
- A keyboard-driven TUI built with tcell, tview, and tvxwidgets.
- An MCP server over stdio for agent-driven development.
- A specialized MCP tool for selecting the next ready task or bug.
- Integration with external coding agents through ACP.
- Layered user and project configuration.

## Project data

Tasking discovers the project root by walking upward from the current directory and stores data in `.tasking`.

Each entity is stored as a separate Markdown file with structured front matter. This format supports manual editing, meaningful version control diffs, and offline work. Dependencies, priorities, timestamps, and deletion markers remain part of the entity data.

Deletion is soft: deleted entities remain in storage and can be restored.

## Configuration

Settings are resolved in the following order, from lowest to highest priority:

1. Built-in defaults.
2. System XDG configuration.
3. User XDG configuration.
4. Project overrides in `.tasking/config.yaml`.
5. Command-line flags.
6. Temporary session changes.

Session state is stored in the XDG state directory. Credentials and tokens must not be stored in project configuration.

## Development

The standard validation workflow for the Go implementation is:

```bash
go test ./...
go test -race ./...
go vet ./...
go build ./cmd/tasking
```

The required minimum test coverage is 60%, with a target of approximately 80%.

Contributor and automation guidance is available in [AGENTS.md](AGENTS.md).

## License

Tasking is available under the [MIT License](LICENSE).
