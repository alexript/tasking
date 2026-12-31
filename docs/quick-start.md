# Quick start

Run Tasking inside an existing project. Root discovery walks upward and prefers an existing `.tasking` directory, then a VCS root (`.git`, `.hg`, or `.svn`), then common project manifests.

```bash
./bin/tasking init
./bin/tasking doctor
./bin/tasking
```

`tasking init` creates `.tasking/entities` and an initial `.tasking/config.yaml`; a `--root` path that does not exist yet is created first, and without `--root` an unresolvable project falls back to the current working directory. Running it again preserves the existing configuration. `tasking doctor` prints a JSON validation report and exits with status 1 when storage is missing or invalid.

Use an explicit project root by placing `--root` before or after the command:

```bash
tasking --root /absolute/path/to/project init
tasking --root /absolute/path/to/project doctor
tasking --root /absolute/path/to/project mcp
tasking doctor --root /absolute/path/to/project
```

Running `tasking` without a command opens the TUI, whose header shows the project path and active screen.

- **Other commands**: Available commands are `init`, `doctor`, `logic list`, `logic show`, `logic validate`, `logic reload`, `mcp`, and `version`. Run `tasking --help` for the complete command and option summary; help exits with status 0.
- **Validating logic**: `logic validate` checks every layer and active hook contract through the shared application service, printing diagnostics to stderr and returning a non-zero status when validation fails.
- **Reloading logic**: `logic reload` reloads external source changes through the same service and prints the reload summary and diagnostics.

Inspect and reload business-logic layers with the same `--root` placement as other commands:

```bash
tasking logic list --root /absolute/path/to/project
tasking logic show --root /absolute/path/to/project readinessRule
tasking logic validate --root /absolute/path/to/project
tasking logic reload --root /absolute/path/to/project
```

`logic list` shows all three layers and override origins, while `logic show` prints a named `.lisp` file or the source of the active definition. Layer syntax, hooks, and diagnostics are covered in [Business-logic sources](business-logic.md).

Configuration flags may appear before or after the command and override project and user settings only for the current invocation:

```bash
tasking --locale ru-RU --theme light --nerdfont never --scrollbars=false
tasking --search-sort priority --search-limit 50 --default-priority-task 10 doctor
```

Available configuration flags are `--locale`, `--theme`, `--nerdfont`, `--scrollbars`, `--git-auto-commit`, `--git-author-name`, `--git-author-email`, `--git-committer-name`, `--git-committer-email`, `--git-template`, `--search-group`, `--search-sort`, `--search-limit`, `--work-selection-mode`, `--project-lock-wait`, and `--default-priority-{epic,story,task,subtask,bug}`. Boolean values use forms such as `--scrollbars` or `--scrollbars=false`. Repeat `--git-template operation=template` to override multiple message templates.

