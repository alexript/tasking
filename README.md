# Tasking

Tasking is a terminal-native operational project management tool written in Go. It keeps epics, stories, tasks, subtasks, and bugs next to the source code in version-controlled Markdown files. A keyboard-driven TUI, an MCP server, and ACP coding-agent integration share the same domain rules and storage service.

![Tasking interface demo](docs/images/demo.gif)

## Requirements and installation

Tasking requires Go 1.25.6 or a compatible newer Go toolchain.

Install the latest published version:

```bash
go install github.com/alexript/tasking@latest
tasking version
```

Build from a source checkout:

```bash
git clone https://github.com/alexript/tasking.git
cd tasking
go build -o bin/tasking .
./bin/tasking version
```

The version command reports both the application version and the storage schema:

```text
tasking dev (storage schema 1)
```

## Documentation

Detailed documentation is split into chapters in the `docs` directory:

| Chapter | Contents |
|---|---|
| [Features](docs/features.md) | What Tasking provides. |
| [Quick start](docs/quick-start.md) | Initializing a project, CLI commands, and running the TUI. |
| [Data model and storage format](docs/data-model.md) | Hierarchy rules, Markdown storage, and linked documents. |
| [Keyboard controls](docs/keyboard-controls.md) | Key bindings for every screen. |
| [Configuration](docs/configuration.md) | Configuration layers, Git auto-commit, themes, and languages. |
| [Business-logic sources](docs/business-logic.md) | Lisp layers, rule hooks, execution limits, and diagnostics. |
| [MCP server](docs/mcp-server.md) | MCP resources, tools, concurrency, and compatibility rules. |
| [ACP agents](docs/acp-agents.md) | Running external coding agents. |
| [Release builds](docs/release-builds.md) | Reproducible multi-platform release binaries. |
| [Development](docs/development.md) | Checks, coverage, and the locale file tool. |

## License

Tasking is available under the [MIT License](LICENSE).
