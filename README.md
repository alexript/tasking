# Tasking

Tasking is a terminal-native operational project management tool written in Go. It keeps epics, stories, tasks, subtasks, and bugs next to the source code in version-controlled Markdown files. A keyboard-driven TUI, an MCP server, and ACP coding-agent integration share the same domain rules and storage service.

![Tasking interface demo](docs/demo.gif)

## Features

- Fixed hierarchy: epic → story → task → subtask or bug.
- Stable, type-prefixed ULID identifiers that survive renames and moves.
- Many-to-many dependencies with self-reference and cycle detection.
- Calculated `ready`, `blocked`, and `done` states, including automatic parent completion.
- Numeric priorities, where `0` is highest and larger values are lower.
- Unicode fuzzy search with filtering, grouping, highlighting, and deterministic sorting.
- Theme-aware Markdown rendering with syntax-highlighted code blocks in details, search previews, and linked documents.
- Soft deletion and restoration without removing Markdown files.
- Linked Markdown documents for every entity kind, with TUI viewing and typed MCP tools.
- Atomic writes, optimistic version checks, project locking, and external-change watching.
- Layered XDG and project configuration with source reporting.
- Nine embedded interface locales with immediate language switching in the TUI.
- MCP resources and typed read/write tools over stdio.
- Deterministic next-work recommendations through `tasking_pick_work` and a ready task/bug list in the TUI.
- External ACP agents with streaming output, cancellation, filesystem and terminal permission prompts, and Tasking MCP access.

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

## Quick start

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

Running `tasking` without a command opens the TUI. The header shows the project path and active screen. Other commands are `init`, `doctor`, `mcp`, and `version`. Run `tasking --help` for the complete command and option summary; help exits with status 0.

Configuration flags may appear before or after the command and override project and user settings only for the current invocation:

```bash
tasking --locale ru-RU --theme light --nerdfont never --scrollbars=false
tasking --search-sort priority --search-limit 50 --default-priority-task 10 doctor
```

Available configuration flags are `--locale`, `--theme`, `--nerdfont`, `--scrollbars`, `--git-auto-commit`, `--git-author-name`, `--git-author-email`, `--git-committer-name`, `--git-committer-email`, `--git-template`, `--search-group`, `--search-sort`, `--search-limit`, `--work-selection-mode`, `--project-lock-wait`, and `--default-priority-{epic,story,task,subtask,bug}`. Boolean values use forms such as `--scrollbars` or `--scrollbars=false`. Repeat `--git-template operation=template` to override multiple message templates.

## Data model

| Kind | Allowed parent | Allowed children | Dependencies |
|---|---|---|---|
| `epic` | none | stories | no |
| `story` | epic | tasks | no |
| `task` | story | subtasks, bugs | yes |
| `subtask` | task | none | yes |
| `bug` | task | none | yes |

IDs use `EPI-`, `STO-`, `TSK-`, `SUB-`, and `BUG-` prefixes followed by a ULID. An entity keeps its ID and filename when renamed or moved. Creating or moving an entity under a deleted or complete parent is rejected with an `invalid_parent` error, except for leaf work: creating a `subtask` or `bug` in a completed `task` succeeds and automatically reopens that task together with its completed story and epic (see Reopen below). The `tasking_create` and `tasking_move` tool descriptions repeat the allowed-parent rule so MCP agents can pick the right parent kind before calling.

Tasks, subtasks, and bugs have a `result` Markdown field for what changed, how the cause was addressed, and how the work was verified. It can be supplied through `tasking_create`, changed through `tasking_update`, or passed directly to `tasking_complete`. Existing entities without a result remain valid.

A task, subtask, or bug is `ready` when it is open, not deleted, and all of its active dependencies are complete. Manual completion is rejected with `entity_blocked` while active dependencies are unfinished. It is `blocked` while an active dependency is incomplete. Completing all active children completes their ancestors and synchronizes their `completed_at` markers. Empty epics and stories remain incomplete, while a task without active children can be completed directly.

Work selection supports `work.selection_mode: default` and `bugs-first`. Default keeps the standard priority, transitive/direct unblock impact, creation time, and ID ordering. Bugs-first ranks every eligible bug before tasks and subtasks while retaining that ordering within each group. The mode changes ranking only; candidate filters and readiness remain identical. `tasking_pick_work` reports `selection_mode` and `selection_group` in its reason, Ready Work shows them in details, and ACP `W` uses the same configured selection. Change the mode in Settings with **Apply session** or **Save**, or for one invocation with `--work-selection-mode bugs-first`.

Similarity ranking uses corpus IDF weights for titles and descriptions, so frequent template words contribute less than distinctive terms. Same-branch candidates retain a structural bonus over cross-epic matches. For assisted linking, use `min_score` around `0.45` only to generate candidates, review reasons and distinctive terms manually, and rerun the search after every added relation because the related-neighbor factor can change subsequent scores. A single shared neighbor is shown as evidence but adds no score; related Dice is enabled only when both entities have at least two distinct relations.

Reopen is an independent operation for every entity kind, including a task, story, or epic whose children are all complete. It clears `completed_at` and sets nullable `reopened_at` to the current UTC timestamp; reopening a descendant applies the same audit timestamp to every automatically reopened ancestor. Repeating reopen on an open entity is an idempotent no-op. An explicitly reopened container stays open when its existing children were completed before `reopened_at`, so new bugs and other child work can be added. Later child completion or related structural lifecycle synchronization can complete it again, with `completed_at` later than the preserved `reopened_at`. The TUI details panel shows the last reopen timestamp, and MCP entity views/resources include `reopened_at`. Creating a subtask or bug in a completed task applies the same reopen semantics automatically: the task and its completed story and epic are reopened in one write under the project lock, `tasking_create` reports them under `reopened`, and already open ancestors stay untouched.

Soft deletion sets `deleted_at`. Deleting an ancestor hides its branch without rewriting descendants. Deleted entities are marked in the separate trash view rather than the main tree. Restoring the ancestor reveals descendants that were not deleted independently.

## Storage format

Project data is stored as follows:

```text
.tasking/
├── config.yaml
├── entities/
.   ├── EPI-01ARZ3NDEKTSV4RRFFQ69G5FAX.md
.   ├── STO-01ARZ3NDEKTSV4RRFFQ69G5FAU.md
.   ├── TSK-01ARZ3NDEKTSV4RRFFQ69G5FAV.md
.   └── BUG-01ARZ3NDEKTSV4RRFFQ69G5FAT.md
└── documents/
    └── DOC-01ARZ3NDEKTSV4RRFFQ69G5FAT.md
```

Each entity has one Markdown file with strict YAML front matter:

```markdown
---
schema: 1
id: TSK-01ARZ3NDEKTSV4RRFFQ69G5FAV
kind: task
title: Implement Markdown storage
priority: 100
parent: STO-01ARZ3NDEKTSV4RRFFQ69G5FAU
depends_on:
    - BUG-01ARZ3NDEKTSV4RRFFQ69G5FAT
result: |-
    Implemented and verified with tests.
created_at: 2026-12-16T12:00:00Z
updated_at: 2026-12-16T12:00:00Z
completed_at: null
reopened_at: null
deleted_at: null
---

Describe the work in ordinary Markdown.
```

Files may be edited outside Tasking. The TUI and MCP server watch entity files and reload external changes. Watch events are resolved by file digest, not timestamps: a debounced snapshot that is behind the disk is re-read before it is applied, so the in-memory index and versions match the file contents regardless of event order or duplicate notifications. Writes use temporary files, synchronization, atomic rename, and a project lock whose waiting time is bounded by `lock.project_wait_seconds` (default 5 seconds); an expired wait returns a structured `lock_busy` error instead of blocking forever. An edit form also checks the original file version before saving, so an external update is reported instead of being overwritten silently.

The front matter parser rejects unknown fields, duplicate YAML keys, invalid identifiers, and unsupported schema versions. `tasking doctor` reports malformed entities, missing or invalid parents and dependencies, duplicate IDs, and dependency cycles.

### Linked documents

Every entity can have any number of Markdown documents for notes, specifications, and research. Press `o` on the main tree to list documents linked to the selected entity, preview one, and press Enter to open its Markdown. Esc returns from the document to the list and then to the tree.

Entity descriptions and documents are rendered as Markdown, including headings, emphasis, lists, quotes, links, tables, inline code, and syntax-highlighted fenced code blocks. Rendering follows the active theme and wraps to the available panel width; normal scrolling works on the rendered text.

Documents use stable `DOC-` identifiers and live in `.tasking/documents/<ID>.md`. Their front matter contains only document metadata and the stable `entity_id`; the body is arbitrary Markdown. Renaming or moving the entity preserves its documents. Documents do not appear in the entity tree, search, readiness, dependencies, `tasking_pick_work`, or parent completion rules. Deleting a document is soft: `deleted_at` is set and the file remains readable by ID.

## Keyboard controls

Up and Down navigate trees and lists. Left and Right scroll the main tree horizontally; a scrollbar on its bottom border shows the position. Space or a mouse click toggles a parent branch. Tab and Backtab move between form fields, Enter activates the selected item, and Esc closes the current screen or form. Ctrl-C quits the application. On non-main screens, `q` also quits when the focused control does not accept literal text input. When the footer is too narrow for every binding, it ends with `… ? all keys`; press `?` for the full list.

`?` also opens help from the regression screens (browser, plan viewer, run and summary, plan form, run history and run detail) whenever the focused control does not accept text input, and closing help returns to the screen it was opened from. While a regression screen is front, the status footer and help list its active bindings next to the main-screen actions, and the run status bindings hide while a deleted plan keeps the run read-only.

Default actions on the main tree:

| Key | Action |
|---|---|
| `u` | Select parent |
| `n` | Select first child |
| `+` / `Ctrl+Right` | Expand the selected branch |
| `-` / `Ctrl+Left` | Collapse the selected branch |
| `[` / `]` | Shorten / grow the tree panel vertically and save the proportions |
| `d` | Select first dependency |
| `b` | Select first entity blocked by the current entity |
| `Insert` | Create an entity |
| `Enter` | Edit title, description, and priority |
| `m` | Move to another valid parent |
| `G` | Create an epic group |
| `R` | Rename the selected epic group |
| `M` | Assign the selected epic to a group or **Ungrouped** |
| `D` | Edit dependencies |
| `x` | Complete or reopen |
| `Delete` | Soft-delete the selected entity or epic group after confirmation |
| `t` | Open deleted entities |
| `T` | Open deleted epic groups |
| `r` | Open the ranked list of ready tasks and bugs |
| `/` | Open fuzzy search |
| `s` | Open settings |
| `v` | Open storage diagnostics; `r` revalidates |
| `o` | List and open documents linked to the selected entity |
| `U` | Browse UX research resources (personas, scenarios, skills, baselines) with a fuzzy filter and previews |
| `A` | Open an ACP session for the selected entity |
| `P` | Open an ACP session for the whole project without entity context |
| `W` | Pick recommended work and open its ACP session with the selection reason, or show blocked candidates and their dependencies |
| `?` | Open help and active bindings |
| `q` | Quit |

Epic groups appear above the permanent **Ungrouped** section in the main tree. `G` opens a group-name form, and `R` opens it for the selected group; both forms preserve the entered name on validation errors, reject empty and duplicate names, and leave state untouched on Cancel. `M` assigns the selected epic to any active group or **Ungrouped** without changing its ID or entity parent. `Delete` asks for confirmation with the number of assigned epics and moves them to **Ungrouped** when confirmed. `T` lists deleted groups separately from deleted entities; Enter, `r`, or a mouse click restores the selected group.

The `A`/`P`/`W` bindings and their footer hints are available only when at least one ACP agent is configured. Applying or saving Settings and external project-configuration changes update them immediately.

In the dependency editor, type to filter candidates, Enter or `a` adds the selected candidate, and `r` removes the selected current dependency. In trash, Enter or `r` restores the selected entity. Search results open in the main tree with Enter. Tab/Backtab cycle between the query, filters, and results; Down moves from the query to filters, and Tab from the last filter reaches the results.

The search screen provides kind, state, parent, priority, creation/update/completion date-range, and deleted-entity filters; grouping by parent, kind, state, or priority; and sorting by relevance, priority, title, ID, creation date, update date, or dependency count. Date boundaries are inclusive RFC3339 timestamps, such as `2026-12-16T12:00:00Z`. Fuzzy matching covers IDs, titles, and Markdown descriptions, with exact ID matches ranked first.

The ready list contains only ready `task` and `bug` leaf entities. Parents, subtasks, completed, deleted, and blocked entities are omitted. It uses the complete PickWork ranking, including priority and transitive/direct unblock impact. Up/Down and mouse selection update details; Enter opens the entity in the main tree. Local and watched external changes refresh the list and its ordering, and an empty state is shown when no work is ready.

`g` opens regression plans for the selected task, subtask, or bug; on an epic or story it shows a hint in the status line instead of opening the browser. Insert creates a plan and `e` edits it from the viewer. `v` toggles deleted plans in the browser, where deleted rows show a `deleted` marker and `u` restores the selected plan with its stored version so it reappears in the active list; the plan viewer offers the same `u` restore while a deleted plan is read-only. The plan form edits the ordered case list with `n`, Ctrl+D, Delete, and Ctrl+Up/Down while preserving existing case IDs; Ctrl+P previews the Markdown draft. `r` starts a run, `p`/`f`/`b`/`s` set case results, and `n` advances through enabled cases to an editable Markdown summary. Ctrl+S records the run against the plan version captured at startup, preserves the draft on a version conflict, and refreshes the latest outcome in the browser and viewer. The plan viewer lists the full run history (date, overall status, and counts for every recorded run, newest first), and `h` opens the history screen where Enter reveals a stored run: its start and finish dates, the plan digest captured at record time, per-case results with notes, and the recorded summary. Runs are append-only: re-running a plan adds a new record and never modifies earlier ones.

`U` opens a single browser for the UX research resources managed by Tasking: personas and scenarios under `.tasking/ux`, research skills under `.agents/skills/ux-researcher`, and saved baselines under `.tasking/ux/baselines`.

**List and filtering.** The list groups resources by type in a fixed order and keeps a deterministic path order inside every group, and marks archived resources. A fuzzy query filters entries over kind, name, and path; a baseline appears once per stable name because its Markdown twin stays hidden while the JSON file exists.

**Preview.** The preview shows the resource ID, file version digest, path, and a short content excerpt, followed by the derivable relations built by the reference index over the saved baselines and the XDG report history:

- for a persona or scenario, every baseline and report run that uses it with the pinned versions (`scenario@N · fixture N · rules N`) and the replay origin;
- for a baseline, its persona, scenario with versions, source report, and the replays of that report.

A baseline preview replaces the raw content with a structured summary of the stable name, the source report, the persona and scenario, the scenario, fixture, and rules versions, the date, the goal status, and whether snapshots are embedded.

**Relations (`v`, outside the filter).** Opens the relations screen of the selected persona, scenario, or baseline: an openable list of the same references, where Enter opens the related baseline in the read-only viewer, the persona or scenario in its structured form, or a report in a read-only report viewer. An archived copy opens through its archive path and is marked archived, and a missing resource is marked missing with a clear error. The report viewer returns to the relations list, and the other transitions return to the browser with the original selection kept.

**Opening a resource (Enter).**

- *Personas* open in a structured persona form with the id, version, name, description, and experience fields. The id is stable after creation and matches the file name. `Ctrl+P` previews the persona as Markdown without YAML noise, `Ctrl+D` duplicates the fields into a new persona with a fresh id while keeping goals, and the goals panel edits the ordered goal list with keyboard and mouse (add, edit, duplicate, delete, reorder, multiline Unicode goals, and non-rewriting warnings for hotkey mentions or presupposed results). `Ctrl+T` runs an isolated smoke check: it first validates persona readiness (unique valid id, positive version, required description, experience, and a meaningful goal), then starts the same isolated machinery as the UX research start with the picked scenario at 120×40 or 80×24, shows loader errors, and finishes through the common finish without changing the original project.
- *Baselines* open in a read-only viewer that shows the stable name, the source report, the persona and scenario, the versions, the date, the goal status, the snapshot presence, the metrics (steps, returns, deadlocks, rule findings), and the JSON and Markdown digests, followed by the report summary; the criteria with achieved status, actual values, and evidence references; the findings ordered by severity and fingerprint with expected, actual, impact, suggestion, and evidence; the evidence list with artifact paths and digests; and the related report identifiers and related baselines. Findings and evidence stay read-only.
    - `Esc` returns to the browser, `p` opens the persona form, `s` opens the scenario form, and `b` jumps to the next baseline sharing the scenario.
    - `r` replays the source report in a new isolated TUI session. It rejects the launch with a clear message while a smoke session is active, closes the replay session manager after the run, and opens a read-only result with the new report ID, source and current goal statuses, per-criterion comparison, step count, and end reason; Esc returns to the baseline.
    - `c` opens a filterable current-report picker whose live read-only preview uses stable finding fingerprints and replay history to show fixed, new, regressed, and unchanged findings, goal and step/return/deadlock/rule-finding deltas, and explicit version incompatibilities, without an aggregate score or any baseline writes; Esc returns to the baseline.
    - `u` opens the update flow for the baseline: it picks a finished report from the XDG runs store and previews the diff of the source report, versions, goal status, snapshot presence, criteria statuses, and findings grouped into fixed, new, and unchanged entries by stable fingerprint before confirmation, and saving rebuilds the baseline from the report. Unchanged content leaves the JSON and Markdown files byte-identical and commits nothing, changed content is written atomically against the stored file versions so a concurrent change fails instead of being overwritten, the old evidence is fully replaced by the new source instead of being mixed, unfinished or project-incompatible reports are rejected, and cancelling writes nothing.
- *Other kinds* open in the resource editor.

**Creating (Insert).** Insert starts creating a resource of the selected group kind: personas and scenarios open their structured forms, skills open the resource editor, and baselines open a creation flow that picks a finished report from the XDG runs store with a filter over report, persona, and scenario identifiers, previews the report (identity, versions, date, goal status, end reason, snapshot presence, metrics, summary, criteria, findings, and evidence), takes a stable baseline name and a copy-snapshots choice, and confirms the save. Reports that did not finish, cannot be read, or reference a missing persona or scenario are rejected, existing baseline names are refused, and saving writes the deterministic JSON and Markdown pair through the same atomic service path without modifying the source report.

**Scenario form.** A structured scenario form offers the id, version, title, goal, and max steps fields, and version and the step limit are validated (positive, 1-1000). `Ctrl+P` previews the goal, the fixture entities, and the criteria count with a warning when the step limit may be too small.

- `Ctrl+F` opens a structured fixture editor: an ordered entity list of epics, stories, tasks, subtasks, and bugs with per-entity forms for id, kind, title, parent, priority, state, description, and dependencies. Add, edit, duplicate, delete, and reorder work from the keyboard and the mouse, the same hierarchy, reference, cycle, and duplicate-id problems the UX harness reports before a session start are shown live, and a fixture edit that removes or modifies existing entities asks for a scenario version bump.
- `Ctrl+K` opens a structured success criteria editor: an ordered criterion list with per-criterion forms for id, description, control_id, and expected, plus optional expectations over the session snapshots: page, focused control, cursor visibility, application state (selected entity, dirty, busy, minimum entity count), and the status line (level and contained text). Add, edit, duplicate, delete, and reorder work from the keyboard and the mouse, criteria that cannot fail live (no observable expectation at all, or a blank matcher value) are rejected with the same message the scenario validation reports, criteria for empty and error states are expressed through the text, state, and status matchers, and a criteria edit that removes or modifies existing criteria asks for a scenario version bump.
- Saving an existing scenario rewrites only the edited top-level fields plus the fixture or criteria block when it changed, keeping every other block byte-for-byte.
- `Ctrl+T` runs an isolated smoke check of the saved scenario: the saved file is validated first and blocking problems are shown as an issue list that returns to the editor, then a persona and the terminal size (120×40 or 80×24) are picked, the same isolated machinery as `tasking_ux_start` starts a session on the fixture, and the screen shows the goal, the criteria with their expectation summaries, and the first snapshot. Enter or Esc finishes through the common finish and saves the report to the XDG runs store; start errors return to the editor while the original project, its entities and configuration, and the session state stay unchanged, and closing the scenario form releases an active smoke session.

**Reference-index safety.** Saving a persona or scenario checks the reference index first: renaming a resource that baselines or reports still point at, and saving a scenario at a scenario or fixture version that no longer matches the pinned ones, raise a confirmation listing every affected reference before anything is written, and cancelling keeps the form and the file untouched; unreferenced resources save without the extra step. Archiving a referenced persona or scenario extends the archive confirmation with the same consequence summary, and the archived copy stays readable for old baselines and replays.

Esc returns from the editor to the browser and from the browser to the tree.

The resource editor keeps skill instructions and YAML content exactly as written. Ctrl+P toggles a Markdown preview of the current content, Ctrl+S shows a two-pane diff of the saved version against the current changes before writing (confirming saves through the versioned service write, cancelling reverts the editor to the saved text), Ctrl+D duplicates the resource, and Ctrl+X archives it after confirmation. Before saving a skill resource the editor validates the skill structure and its use by the project skill loader: SKILL.md must exist in the skill directory, stay readable text with a parseable YAML front matter (a broken front matter in a saved SKILL.md blocks the write, missing name or description is a warning), and the relative Markdown links of the effective SKILL.md must resolve inside the skill directory; a missing link target or a target equal to the file being saved is handled accordingly, and similar-looking secrets are reported as warnings. After a successful save the editor runs a smoke check through the skill loader contract and reports the loaded skill in the status bar.

On the ACP screen, Enter sends a prompt, Ctrl-X cancels the current prompt, Ctrl-R reconnects after a failure with the same entity context, and Esc closes the session. The persistent footer spinner indicates agent startup and pending prompts.

## Configuration

Configuration is merged from lowest to highest priority:

1. Built-in defaults.
2. System files at `tasking/config.yaml` under the directories in `XDG_CONFIG_DIRS` (normally `/etc/xdg/tasking/config.yaml`; on Windows, `%ProgramData%\tasking\config.yaml`).
3. User configuration at `$XDG_CONFIG_HOME/tasking/config.yaml`, or `$HOME/.config/tasking/config.yaml`.
4. Project overrides in `.tasking/config.yaml`.
5. Command-line values for the current invocation.
6. Temporary session values.

Project configuration requires `schema_version: 1`; missing or unsupported versions are rejected, and Tasking writes the field when creating the file. Project overrides can change presentation, search, key bindings, and ACP agents for everyone using the repository. The settings screen displays effective values and their sources, saves to the user or project layer, and resets individual project keys to their inherited values. **Apply session** applies changes temporarily without writing configuration files and marks the status message as temporary.

A project configuration example:

```yaml
schema_version: 1
locale: en-US
theme: dark
nerdfont: auto
scrollbars: true
git:
    auto_commit:
        enabled: true
        author:
            name: ""
            email: ""
        committer:
            name: ""
            email: ""
        templates:
            create: "tasking: create {{.Kind}} {{.ID}} {{.Title}}"
default_priority:
    epic: 20
    story: 20
    task: 20
    subtask: 20
    bug: 20
search:
    group: state
    sort: priority
    limit: 100
work:
    selection_mode: default
lock:
    project_wait_seconds: 5
keys:
    entity.create: C
    search.open:
        - /
        - f
agents:
    coding-agent:
        command: /usr/local/bin/coding-agent
        args:
            - acp
        cwd: ${HOME}/src/example
        env:
            LOG_LEVEL: ${LOG_LEVEL}
        allow_read: true
        allow_write: true
        allow_terminal: false
```

### Automatic Git commits

The built-in `git.auto_commit` defaults are:

- `enabled: true`;
- empty `author.name`, `author.email`, `committer.name`, and `committer.email`, so Git identity configuration is used;
- an empty `templates` map, so built-in per-operation messages are used.

A project override can define identities and selected message templates without changing unrelated settings:

```yaml
schema_version: 1
git:
  auto_commit:
    enabled: true
    author:
      name: Project Automation
      email: tasking@example.com
    committer:
      name: Project Automation
      email: tasking@example.com
    templates:
      create: "task: {{.ID}} {{.Title}}"
      document.update: "docs: update {{.ID}} {{.Title}}"
      config: "chore: update Tasking project settings"
      ux.save_baseline: "docs: save UX baseline {{.ID}}"
```

For each signature, explicit operation-request fields have highest priority, followed by Tasking overrides and Git configuration (`author.*` or `committer.*`, then `user.name` and `user.email`). Empty committer fields inherit the resolved author. Both author and committer require a non-empty name and email. A missing identity returns a Git commit error: the resource remains saved, but no commit or ref update is created. Author and committer timestamps use the same clock value, and identity overrides affect only new commits.

Built-in subjects include `tasking: create task TSK-… Add storage`, `tasking: dependencies bug BUG-… Broken`, `tasking: update document DOC-… Notes`, and `tasking: update project configuration`. Other operations, including UX batches, use `tasking: <operation> <N> resources`. Built-in long subjects are truncated deterministically to 72 Unicode characters.

Custom templates are available for `create`, `update`, `move`, `complete`, `reopen`, `delete`, `restore`, `dependencies`, `document.create`, `document.update`, `document.delete`, `config`, `ux.update`, `ux.save_baseline`, `ux.update_baseline`, and `batch`. They use Go `text/template` with typed fields `.Operation`, `.Kind`, `.ID`, `.Title`, `.Paths`, `.Count`, `.ChangeSummary`, `.EntityIDs`, `.DocumentIDs`, and `.Resources`. Unknown fields, invalid syntax, empty output, and custom subjects longer than 72 Unicode characters are rejected before saving. The Settings preview shows the selected operation and whether its template comes from a default, configuration layer, or editor.

For example, the `create` template above produces a message like this; Tasking appends the structured body to built-in and custom messages:

```text
task: TSK-01JEXAMPLE0000000000000 Add storage

Operation: create
Entities:
  - TSK-01JEXAMPLE0000000000000
Changes: 1 added
Paths:
  - .tasking/entities/TSK-01JEXAMPLE0000000000000.md
```

When auto-commit is enabled and the project belongs to a Git worktree, each successful entity or related-document mutation creates one commit with the exact canonical Markdown paths from that service call, including automatic parent completion. Document messages include both DOC-ID and entity_id. Project Settings Save and Reset create a config commit listing changed keys without their values; user XDG configuration is excluded. Tasking-managed edits under `.tasking/ux/personas`, `.tasking/ux/scenarios`, `.tasking/ux/baselines`, and `.agents/skills/ux-researcher` use the same project-scoped write decorator. Saving a UX baseline creates one `ux.save_baseline` commit containing its JSON, Markdown, and embedded snapshots.

No-op and read-only calls create no commits. CLI and temporary session overrides, user XDG configuration, XDG state, isolated UX projects, and UX run reports are never added to source-project commits. A disabling project change receives the final commit and subsequent mutations stop committing after the effective configuration reloads. Nested project paths are translated relative to the worktree, and ignored new resources are skipped by the path policy.

Commits use low-level Git objects derived from HEAD. Tasking honors native `index.lock` before creating a commit and atomically synchronizes only committed paths whose stage-0 index entries matched the old HEAD and whose worktree content matches the new canonical blob. The index write is serialized across Tasking processes by the repository lock, rebuilt from the current on-disk index, and retried with a compare-and-swap check when the file moves between read and write, so entries committed by other processes are never dropped and the index never contradicts HEAD or the worktree. Staged changes to those paths, unmerged entries, other staged/unstaged/untracked files, and other linked-worktree indexes are preserved. Unsupported index versions, flags, or optional extensions remain byte-identical and produce a typed `git index update failed` error instead of a lossy rewrite. A tree no-op never infers stale state from HEAD's parent: deliberately staged parent versions are preserved, and stale post-failure state returns an explicit conflict without another commit. Tasking does not push; publishing commits remains an explicit user operation. Without a Git worktree the integration is a no-op. Effective Git values and their sources are shown in Settings and Diagnostics.

### Entity and search defaults

`default_priority` controls the initial priority in the entity creation form. Every kind defaults to `20` and can be changed independently in the settings dialog or in any configuration layer. Values must be non-negative integers.

`lock.project_wait_seconds` bounds how long a write waits for the project lock before failing. The default is `5` seconds; `0` keeps waiting until the caller cancels. Every configuration layer accepts the key, and `--project-lock-wait <seconds>` overrides it for one invocation. When the wait expires, the operation is rejected with the structured `lock_busy` error, whose `action` field tells the agent to wait for the current holder and retry; cancelling the caller's context still cancels the wait.

`search.sort`, `search.group`, and `search.limit` control the initial TUI search view. The MCP `tasking_search` tool inherits the configured limit; its optional `limit` argument overrides it, and `0` disables the limit. Sort and group values are validated in the settings dialog.

### Interface language

Tasking supports English (`en-US`), Russian (`ru-RU`), French (`fr-FR`), German (`de-DE`), Italian (`it-IT`), Spanish (`es-ES`), Japanese (`ja-JP`), Traditional Chinese (`zh-TW`), and Korean (`ko-KR`). Select **Language** on the settings screen and use **Save** for the user or project layer, or **Apply session** for a temporary change. The open TUI is translated immediately.

Set `locale` in any configuration layer or use the current-invocation flag:

```bash
tasking --locale ru-RU
tasking doctor --locale fr-CA
```

Without an explicit setting, Tasking checks `LC_ALL`, `LC_MESSAGES`, and `LANG`, then falls back to `en-US`. Language-only and regional forms are normalized, including `en_GB.UTF-8` → `en-US`, `ru_RU.UTF-8` → `ru-RU`, and `zh-Hant-HK` → `zh-TW`. Unsupported system locales fall back to English. An unsupported locale explicitly set in configuration or on the command line returns an error. Translation catalogs are embedded in the executable; missing catalog entries fall back to English while entity IDs, action IDs, configuration keys, and MCP error codes remain stable.

### Color themes

The settings screen provides a drop-down with display labels for all available themes. Built-in names are `default`, `dark`, `light`, `catppuccin-latte`, `catppuccin-frappe`, `catppuccin-macchiato`, and `catppuccin-mocha`. Selecting a theme applies its complete tview palette and semantic colors immediately; the selected name is saved in the chosen user or project configuration layer.

User themes are loaded from every `tasking/themes` directory in the XDG configuration paths, including `$XDG_CONFIG_HOME/tasking/themes` and each `XDG_CONFIG_DIRS/tasking/themes`. Any number of `.yaml` and `.yml` files is supported, with one theme per file. A theme with the same `name` overrides one from a lower-priority XDG directory. Built-in names are reserved.

Example `~/.config/tasking/themes/personal.yaml`:

```yaml
name: personal
label: Personal Night
primitive-background: "#101018"
contrast-background: "#242438"
more-contrast-background: "#383858"
border: "#8080a0"
title: "#c0a0ff"
graphics: "#80d0f0"
primary-text: "#e0e0f0"
secondary-text: "#f0d080"
tertiary-text: "#9090a8"
inverse-text: "#101018"
contrast-secondary-text: "#b0b0c8"
accent: "#80d0f0"
muted: "#9090a8"
highlight: "#f0d080"
error: "#f08090"
```

`name` is required and is the value saved in `theme`; `label` is optional display text. Colors accept `#rrggbb` values and color names supported by tcell. Omitted fields inherit the corresponding `default` value. The first eleven fields map to `tview.Theme`; `accent`, `muted`, `highlight`, and `error` control headings and groups, secondary dependency text, status and search highlighting, and error messages respectively.

For readable custom controls, target a WCAG contrast ratio of at least 4.5:1 for text. `contrast-background` is used behind input fields, drop-downs, checkboxes, and inactive buttons; `more-contrast-background` is used for focused/editing content and the selected tree row. Check `primary-text`, `secondary-text`, `contrast-secondary-text`, `muted`, `highlight`, and `error` against the backgrounds where they appear, including the inverse foreground on an activated `highlight` button.

Nerd Font modes are `auto`, `never`, and `always`; `auto` enables icons when `NERDFONT=1`. With Nerd Font enabled, Tasking uses a centralized set of icons for entity kinds, states, actions, panels, dialogs, documents, search, settings, help, and ACP, plus rounded panel corners. With `never`, the existing text markers, standard symbols, and rectangular borders are fully restored. Changes through **Apply session** or **Save** update the open interface immediately.

Key overrides accept a single character, a tcell key name such as `Delete`, or a list of either. Every action must retain at least one binding, and conflicting keys are rejected. Registered hotkeys are scoped to the main screen: they react no matter which panel received a mouse click, and they stay available while scrolling the details or dependencies panels. Other screens, forms, and dialogs own their keys through their own input captures, text inputs always receive their literal characters, `Esc` closes the active screen or dialog, and `Ctrl-C` always quits. The configurable action IDs are `application.quit`, `navigation.parent`, `navigation.child`, `navigation.expand`, `navigation.collapse`, `layout.tree-narrower`, `layout.tree-wider`, `navigation.dependency`, `navigation.blocked`, `entity.create`, `entity.edit`, `entity.move`, `entity.dependencies`, `entity.toggle-complete`, `entity.delete`, `entity.trash`, `search.open`, `settings.open`, `diagnostics.open`, `document.list`, `help.open`, `agent.open`, `agent.project`, `agent.pick-work`, and `work.ready`.

Do not put credentials or tokens in `.tasking/config.yaml`. Literal values under keys whose names suggest secrets are rejected, including keys ending in `_env`; recognizable credential formats are rejected under any key. Use an exact `$NAME` or `${NAME}` environment reference instead, for example `GITHUB_TOKEN: $GITHUB_TOKEN`. Ordinary non-sensitive environment values remain allowed. Command-line and session changes are not written to configuration files.

The selected entity, expanded and collapsed branches, and panel proportions are stored per project under `$XDG_STATE_HOME/tasking/projects`, or `$HOME/.local/state/tasking/projects`, rather than in the repository.

UX runs are stored under the same project-specific directory as deterministic ZIP archives in `ux/runs/<report-id>.zip`, built with the Go standard library `archive/zip` and `compress/flate` (BSD-licensed stdlib, no cgo and no external archivers). Each archive contains sorted entries `report.json`, `report.md`, `steps.jsonl`, `events.jsonl`, relative `screens/*.json` evidence protected by SHA-256, and a `manifest.json` (schema 1) listing every file's relative path, size, and SHA-256; entries carry fixed timestamps and mode 0644 so the same report always produces identical archive bytes. The archive is written to a temporary file, read back and verified against the manifest, then published with an atomic rename; a corrupt or incomplete archive never replaces the previous result, and re-saving an unchanged report leaves the archive untouched. Reading supports both ZIP archives and uncompressed `ux/runs/<report-id>` directories written by earlier versions: absolute paths, `..`, backslashes, directory and symlink entries (zip-slip) are rejected, entry count, entry size, and total unpacked size are limited, and an unknown manifest schema or hash mismatch returns a structured error instead of partial data. Each session uses an isolated temporary project and removes it at finish, timeout, cancellation, or server shutdown. User configuration is read-only during research; project-setting writes affect only that temporary project. Versioned baselines are stored explicitly in `.tasking/ux/baselines`, separate from XDG runs.

## MCP server

Start an MCP server over stdio:

```bash
tasking --root /absolute/path/to/project mcp
```

### Storage compatibility and MCP restart

An MCP process checks storage capabilities before strict YAML decoding. Current optional entity capabilities include `entity.result` and `entity.reopened_at`. A nullable field containing `null` remains backward compatible; a stored value requires a process that understands that field. Unknown non-null fields and unsupported schema versions are reported as compatibility errors rather than as a list of unrelated parse failures.

Writes are rejected without changing resources until the MCP process is restarted with a compatible Tasking version. The structured error contains one violation and no per-file path flood:

```json
{
  "code": "storage_incompatible",
  "storage_schema": 1,
  "supported_schema": 1,
  "required_capabilities": ["entity.reopened_at"],
  "supported_capabilities": ["entity.result"],
  "server_version": "dev",
  "action": "Restart or update the MCP process with a Tasking version that supports the required storage capabilities."
}
```

`tasking_validate` returns the same compact information in `compatibility`, with `valid: false`. CLI `doctor` includes the aggregate compatibility object, and TUI Diagnostics shows one incompatibility entry. Restart the MCP server after upgrading Tasking or opening storage written by a newer version; a restarted compatible server can perform the same operation normally.

### Concurrent MCP processes

Several Tasking processes, including independent MCP servers over the same project, serialize all writes with a project lock whose wait is bounded by `lock.project_wait_seconds`. To avoid a lost update, read the entity first and pass its `version` back as `expected_version`; a competing writer rejects the stale write with structured `version_conflict`, after which the caller reads a fresh version and retries. Updates without `expected_version` are last-write-wins. When the lock is busy longer than the configured wait, the tool returns `lock_busy` with a retry hint instead of blocking. MCP reads reload storage from disk before responding, so one process observes another process's completed writes immediately. `tasking_validate`, `tasking_tree`, and `tasking_search` stay consistent across processes because every write is atomic and the in-memory index is reconciled with the disk by file digest.

A typical MCP client process configuration is:

```json
{
  "mcpServers": {
    "tasking": {
      "command": "/absolute/path/to/tasking",
      "args": ["--root", "/absolute/path/to/project", "mcp"]
    }
  }
}
```

Stdout is reserved for JSON-RPC; server logs go to stderr. The server uses the official Model Context Protocol Go SDK and the same application service as the TUI.

Resources:

- `tasking://project` — project metadata and validation information.
- `tasking://tree` — hierarchy with states and relations.
- `tasking://ready` — entities ready for work.
- `tasking://entities/{id}` — one entity with metadata, Markdown, state, and relations.

Tools:

- Read: `tasking_search`, `tasking_get`, `tasking_tree`, `tasking_ready`, `tasking_find_similar`, `tasking_find_parent_candidates`, `tasking_find_complex_tasks`, `tasking_plan_decomposition`, `tasking_related`, `tasking_analyze_priorities`, `tasking_validate`.
- Write: `tasking_create`, `tasking_update`, `tasking_move`, `tasking_set_dependencies`, `tasking_link_related`, `tasking_unlink_related`, `tasking_adjust_priorities`, `tasking_decompose_task`, `tasking_complete`, `tasking_reopen`, `tasking_delete`, `tasking_restore`.
- Documents: `tasking_document_create`, `tasking_document_list`, `tasking_document_get`, `tasking_document_update`, `tasking_document_delete`.
- UX research: `tasking_ux_start`, `tasking_ux_action`, `tasking_ux_observe`, `tasking_ux_finish`, `tasking_ux_create_tasks`, `tasking_ux_replay`, `tasking_ux_compare`, `tasking_ux_save_baseline`.
- Work selection: `tasking_pick_work`.
- Regression: `tasking_regression_plan_create`, `tasking_regression_plan_list`, `tasking_regression_plan_get`, `tasking_regression_plan_update`, `tasking_regression_plan_delete`, `tasking_regression_plan_restore`, `tasking_regression_run_record`.

Document tools use typed inputs and outputs with `id`, `title`, `entity_id`, `content`, timestamps, and `deleted_at`; reads and mutations also include canonical Markdown. `tasking_document_list` requires `entity_id` and returns only active documents linked to that entity, sorted by creation time and ID. Update accepts optional `title` and `content`; delete preserves the file and sets `deleted_at`.

`tasking_related` lists the task, subtask, or bug entities related to the given ID regardless of which side stores the relation, each with the canonical pair IDs (`holder` is the lexicographically smaller ID, `other` the counterpart). Related entities keep their real state: a deleted counterpart is still listed as `deleted` instead of being hidden, and an entity without relations returns an empty list. Epics and stories cannot hold relations and return a structured error.

`tasking_analyze_priorities` performs a read-only, deterministic priority analysis of a single entity (`id`), a branch (`ancestor_id` restricts the scope to descendants), or the whole project. Observations report hierarchy and dependency anomalies (missing parent, parent cycle, non-epic ancestor, missing or invalid dependency) with stable IDs and `critical`, `warning`, or `info` severity. Recommendations reuse the priority heuristics and carry stable IDs, current and suggested values, score, reasons, and numeric factors, sorted by score with deterministic tie-breakers. The response echoes the applied defaults for `kinds`, `min_score`, and `limit`; unknown IDs and invalid filters return structured errors.

`tasking_find_parent_candidates` ranks existing entities as parents for a new `task` or `bug` draft (`kind` and `title` required, optional `description`, `ancestor_id`, `min_score`, `limit`). Task drafts are matched against active stories and bug drafts against active tasks; done and deleted entities are excluded, and epics or stories appear only as ancestor context in the full ancestor chain, never as a direct parent contrary to the hierarchy rules. Scoring reuses the local deterministic similarity service (Unicode/case/whitespace normalization, title and description with IDF weighting, kind compatibility, and branch closeness through ancestor titles) without LLM or network calls. Each candidate carries the proposed `parent_id`, a full entity view, the ancestor chain, the score, and explainable reasons; results are sorted by score with deterministic tie-breakers, the response echoes the applied defaults, and the tool never creates entities or changes parents. Unsupported kinds and empty titles return structured errors.

`tasking_find_complex_tasks` ranks open tasks by the local `complexity-v1` score for decomposition recommendations, with optional `ancestor_id`, `min_score`, `limit`, and `include_done` (false by default; deleted tasks are always excluded). Every candidate reports the algorithm version, the score with weighted signals and text evidence, the text/context volume, existing active subtask and bug children with their states, unfinished dependencies, readiness, and a `suitable` flag with machine-readable reasons (`no_complexity_signals`, `already_decomposed`, `blocked`, `done`) so an agent can pick a task that is actually worth and ready for decomposition. Results are sorted by score with deterministic tie-breakers and repeat calls on unchanged data reproduce the same list; the response echoes the applied defaults, invalid filters return structured errors, and nothing is written.

`tasking_plan_decomposition` drafts ordered subtask plans for an active task or childless subtask from its own description (`id` required, optional `refinement`), without writing anything. The local planner extracts independent results from Markdown list items and semicolon- or conjunction-separated outcomes, keeps their original wording as draft titles and descriptions, inherits the source priority, and never invents requirements or dependencies; drafts carry stable indexes so later creation steps can wire dependencies explicitly. Decomposing a subtask plans sibling drafts for its parent task and warns that the source subtask is completed with a decomposition result during the apply step. The output includes a stable plan fingerprint, the source entity with its version, complexity signals, existing active children, and warnings (existing children, unclear acceptance, a single outcome, or nothing extractable). Ambiguous prose returns `needs_clarification` with a question instead of a plan, and the agent can retry with `refinement` containing the outcomes as newline- or semicolon-separated items. Unknown IDs, kinds other than task and subtask, subtasks with active children, and done or deleted tasks and subtasks return structured errors.

`tasking_regression_plan_list` (`entity_id`, `include_deleted`; deleted plans hidden by default) and `tasking_regression_plan_get` (`id`, optional `include_runs`) return deterministic regression plan views: cases with IDs, steps, priorities, and enabled flags, the latest run with pass/fail/blocked/skipped/not_run counts and overall status, and the plan file version; get additionally returns the canonical Markdown and, with `include_runs`, the full run history sorted by creation time and ID. Plans keep their stored data regardless of the target entity state, an unknown parent filter returns an empty list, and unknown plan IDs return structured `not_found` errors.

`tasking_regression_plan_create` creates a regression plan for an active task, subtask, or bug (`entity_id`, `title`, optional `description` and `cases` with `title`, `preconditions`, `steps`, `expected`, `priority`, `enabled`; cases default to priority 0 and enabled). The response returns the created plan ID, the full plan view with the file version, the canonical Markdown, and a computed case summary (`total`/`enabled`/`disabled`). An unknown or deleted target, an unsupported target kind, an empty title, or an invalid case (enabled cases need a title, an expected result, and at least one non-empty step) rejects the whole call with structured errors and creates no plan file or index entry.

`tasking_regression_plan_update` replaces plan metadata and the full ordered case list (`id`, optional `expected_version`, optional `title`, `description`, and `cases`; omitted fields stay unchanged, omitted `cases` keep the existing list). Cases passed with their existing IDs keep them across the update so run results stay addressable; cases without an ID receive fresh IDs. A repeated identical update returns `changed=false` without writing, a stale `expected_version` returns `version_conflict`, and invalid cases reject the whole write; run history is never modified. `tasking_regression_plan_delete` and `tasking_regression_plan_restore` soft-delete and restore plans with `id` and optional `expected_version`; repeats return `changed=false` and both keep the plan file and its run history intact.

`tasking_regression_run_record` appends a run to a plan (`plan_id`, optional `expected_version` of the plan file, optional `started_at`/`finished_at` defaulting to the current time, per-case `results` with `case_id`, `status` (`pass`, `fail`, `blocked`, `skipped`, `not_run`), and `note`, optional Markdown `summary`). Every enabled case must appear exactly once with a valid status, disabled cases accept only `skipped` or `not_run` and default to `skipped`. The response returns the run ID, the plan digest it was recorded against, the full results, and computed pass/fail/blocked/skipped/not_run counts with the overall status. Unknown plans return `not_found`, a deleted plan, an unknown or duplicate case, a missing result for an enabled case, or an invalid status return structured errors, and a stale plan version returns `version_conflict`; failed calls write no run.

`tasking_link_related` connects two task, subtask, or bug entities as related (`id`, `related_id`, optional `expected_version` of the `id` entity) and returns `created`, the canonical pair (`holder` is the lexicographically smaller ID), and fresh views with versions of both sides. The call is idempotent in both directions: an existing pair, in either direction, returns `created=false` without writing anything; self-links, epic or story sources or counterparts, deleted entities, unknown IDs, and stale versions return structured `invalid_argument`, `not_found`, or `version_conflict` errors without partial writes, and dependencies and parents are never modified.

`tasking_unlink_related` removes the relation between two entities with the same inputs and returns `removed`, the canonical pair, the source view with its fresh version, and the current relation list of the source. Removing an absent pair is a safe no-op with `removed=false` in either direction, self-links are rejected with `invalid_argument`, and unknown IDs and stale versions return `not_found` and `version_conflict` without changing any Markdown; only the relation is removed, entities, dependencies, and parents stay untouched.

`tasking_adjust_priorities` previews or atomically applies a batch of priority changes from explicit `{id, priority, expected_version}` items or `recommendation_ids` from `tasking_analyze_priorities`; `dry_run` defaults to true and `dry_run: false` is the explicit confirmation that applies the batch. Every entry reports per-entity before/after priority metrics, the entity view with its version, and the applied recommendation ID; the response separates preview, no-ops, and applied changes and carries the ranking impact across sibling, branch, ready-work, and pick-work orderings. The batch is revalidated under the project lock, so any stale version or invalid item rejects the whole operation without partial writes, unknown or vanished recommendations return structured errors, and repeating the same apply is an idempotent no-op.

`tasking_decompose_task` creates the subtasks of a decomposition plan for an active task or splits a childless subtask into sibling subtasks of its parent task (`id`, optional `expected_version` of the parent task, or of the source subtask when decomposing a subtask, `fingerprint` from `tasking_plan_decomposition`, optional `refinement` with the same clarification text the plan was built from so the fingerprint can be reproduced, explicit `subtasks` the agent may edit, optional `source_result` overriding the default `Decomposed` result recorded on a decomposed subtask, `dry_run` true by default). An empty subtasks list with a matching fingerprint applies the planned drafts as-is; a mismatching fingerprint reports the current plan fingerprint and reminds the caller to pass the same refinement, a stale parent or source version, duplicate draft titles, an ambiguous dedup marker, a decomposed subtask with unfinished dependencies, or an empty draft list rejects the whole operation. The output names the source entity being decomposed separately from the parent task that receives the drafts. The preview reports each draft as `create`, `no_op` with an existing child ID and state when the plan was already applied, or `conflict` when a dedup marker matches several existing subtasks, plus the dependency graph by batch index, the parent metrics, and the impact: the parent leaves the pick-work leaf ranking once it has active subtasks and its projected state becomes `open`. Applying creates the whole batch in one transaction under the project lock, validates non-empty unique titles, applies `default_priority.subtask` when no explicit priority is given, resolves `depends_on` indexes into real subtask IDs with cycle detection, keeps the parent title, description, priority, and state untouched, and stamps each created subtask with a plan fingerprint marker so repeating the same plan reports the existing children as no-ops instead of creating duplicates. Decomposing a subtask completes the source with the decomposition result in the same transaction, so the parent task completes automatically when every remaining child is done; a done or deleted source and a subtask with active children return structured errors.

`tasking_create` supports the follow-up workflow for closed work: creating a `subtask` or `bug` in a completed `task` reopens that task together with its completed story and epic in the same write and returns them under `reopened` as fresh entity views with new versions, so the agent can continue without preliminary `tasking_reopen` calls. Creations under an open parent have no `reopened` field, hidden parents and every other creation under a completed parent return structured `invalid_parent`, and a repeated creation on the already reopened task reports nothing extra.

Every entity returned by MCP reads, resources, work selection, and mutations includes a `version` object with the SHA-256 `digest` and `exists` flag of its canonical Markdown file. To prevent a lost update, pass the version obtained from an earlier response back to `tasking_update`:

```json
{
  "id": "TSK-01J...",
  "title": "Updated safely",
  "expected_version": {"digest": "SHA-256 digest from tasking_get", "exists": true}
}
```

If another process changes the file first, the update is rejected with structured `version_conflict` and does not overwrite the newer content. Read a fresh entity and use its new `version` before retrying. When another Tasking process holds the project lock longer than `lock.project_wait_seconds`, the tool returns structured `lock_busy` with a retry hint instead of blocking; retrying the same call later succeeds without any cleanup. MCP entity and document reads reload storage from disk before responding, so a second process observes completed writes immediately without waiting for filesystem notifications.

`tasking_ux_start` loads a persona and scenario from `.tasking/ux`, starts one isolated SimulationScreen session, and returns its goal, success criteria, and first snapshot. Criteria declare observable expectations over the final or any transient step snapshot: contained text in a control value or label (`control_id` plus `expected`) or in the page text (`expected`), the page name (`page`), the focused control (`focus`), cursor visibility (`cursor_visible`), the application state (`state_selected`, `state_dirty`, `state_busy`, `state_min_entities`), and the status line (`status_level` info or error, `status_contains`); a criterion is achieved when every declared expectation holds on the same snapshot, and criteria without any observable expectation, with blank matcher values, or with an unknown status level are rejected by scenario validation. This repository provides versioned `newcomer` and `experienced` personas plus `create-first-task`, `find-and-edit-task`, and `change-theme` scenarios. Their service-backed fixtures and success criteria are tested at 120×40 and 80×24. `tasking_ux_action` requires an expectation and exactly one `key`, `text`, `click`, or `resize` action. It returns the step number, snapshot, state changes, and step-limit status. Only one session can be active; it is cleaned up on timeout, cancellation, or MCP server shutdown without modifying the source project. An active session keeps the persona, scenario, skill, and baseline definitions it was started with for its whole lifetime: editing those files while a session runs neither affects the session nor invokes actions in it, and new start or replay calls use the saved versions.

`tasking_ux_observe` records category, severity, expected, actual, impact, optional control and suggestion, with the current screen and action log attached as evidence. `tasking_ux_finish` accepts a summary and goal status, evaluates scenario criteria and deterministic rules, and packs the report into the deterministic ZIP archive under the Tasking XDG state directory. The response includes the report ID, paths, findings, counters, and end reason; `paths.archive` is the filesystem path of the ZIP archive and `paths.report_json`, `paths.report_markdown`, and `paths.steps_jsonl` are entry names inside it. Repeating finish returns the same report without duplicating artifacts or restarting the driver. Agent and deterministic-rule findings receive stable fingerprints based on normalized problem content, scenario, screen, and control, excluding report IDs, timestamps, and evidence paths.

`tasking_ux_create_tasks` turns report findings into Markdown bug drafts. It accepts `report_id`, `parent_id`, `min_severity`, optional `priority`, and `dry_run` (true by default). The response separates planned, duplicates, created, skipped, and conflicts; creating a bug in a completed parent task reopens the task with its completed story and epic, and the response lists those views under `reopened`. Actual creation goes through the domain service and uses `default_priority.bug` unless overridden. Repeating the operation does not create duplicates; completed or deleted duplicates require explicit reopen or restore. Dry runs do not change storage, and per-entity creation errors are reported without deleting the report. Review the draft first:

```json
{"report_id":"RPT-...","parent_id":"TSK-...","min_severity":"medium","dry_run":true}
```

Repeat with `"dry_run":false` only after confirming the planned bugs and selected parent.

`tasking_ux_replay` loads a saved report and repeats its key/text/click/resize actions in a new isolated session with the recorded terminal size. It validates scenario, fixture, and rules versions, compares success criteria with the baseline, and saves a new report containing `replay_of_report_id`. Invalid or unknown actions stop replay without changing the source project or baseline report.

`tasking_ux_compare` accepts baseline and current report IDs and returns fixed, new, regressed, and unchanged findings in deterministic fingerprint order. A finding that reappears after disappearing is regressed when it is present in the replay history. The comparison includes goal status, action, return, deadlock, and deterministic-rule counts with deltas, plus explicit scenario/rules incompatibilities. It intentionally provides no aggregate UX score.

`tasking_ux_save_baseline` saves a selected report under a stable name in `.tasking/ux/baselines` as deterministic JSON and Markdown using atomic writes. Baselines retain source and version metadata, findings, criteria, and metrics for later comparison after XDG state cleanup. Temporary snapshots are omitted unless `copy_snapshots` is explicitly true. Saving an unchanged baseline leaves its files byte-identical and creates no commit. With auto-commit enabled, both baseline artifacts and any embedded snapshots are committed together to the selected user project; UX session fixtures and XDG run artifacts remain excluded.

For `subtask` and `bug`, `tasking_complete` requires a non-whitespace `result`, either already stored or supplied in the same call. Other kinds retain their existing completion rules. A missing or blank result returns a structured `invalid_argument` error with `entity_id` and `field: "result"`; neither `completed_at` nor the stored file changes. The check also applies when completing an entity again after `tasking_reopen`. Reopen responses, entity resources, and canonical Markdown include the preserved `reopened_at` timestamp; automatic ancestor reopening is included in the same service operation and Git ChangeSet.

```json
{"id": "BUG-01ARZ3NDEKTSV4RRFFQ69G5FAT", "result": "Fixed the cause and verified it with protocol tests."}
```

`tasking_search` accepts optional `created`, `updated`, and `completed` objects with inclusive `from` and `to` RFC3339 timestamps. For example, `"created": {"from": "2026-12-01T00:00:00Z", "to": "2026-12-31T23:59:59Z"}` selects entities created in December. Entities without `completed_at` do not match a completion-date filter.

Every `tasking_search` response also includes a `counts` object: `total` is the number of matches before `limit` truncation, and `states` and `kinds` counter maps aggregate the same match set. Aggregated questions, such as how many open tasks exist, are therefore answerable from a limited response without fetching full entities.

`tasking_pick_work` selects a ready task without active children, subtask, or bug. It accepts optional `ancestor_id`, `kinds`, `limit`, and `exclude_ids` filters. Candidates are ranked deterministically by priority, number of transitively unblocked entities, number of directly unblocked entities, creation time, and ID. The response includes the selected entity, alternatives, ranking reasons, and blocked candidates with their blocking dependencies. The operation only recommends work; it does not mutate storage.

## ACP agents

Tasking acts as an ACP client and starts configured external agent processes. Configure agents under `agents` as shown above. `command` is required; `args`, `cwd`, `env`, `allow_read`, `allow_write`, and `allow_terminal` are optional. Environment references in `cwd` and `env` values are expanded when configuration is loaded.

In Settings, the **Agents** selector opens a structured editor without raw YAML editing. **Add agent** creates an entry; selecting an existing agent opens its name, command, arguments, working directory, environment, and permission switches, with Save, Duplicate, and Delete actions. Entries are name-sorted and show the command and configuration source. Environment entries use one unique `KEY=VALUE` pair per line. Project scope rejects secret literals; use exact environment references such as `$API_TOKEN`. Changes are applied through the same Settings **Apply session** or **Save** action as other preferences.

The `allow_*` options advertise filesystem and terminal capabilities to the agent. Requests still require an Allow/Deny decision in the TUI. File access is confined to the project root, including checks for symlink escapes. Closing or cancelling a session also cancels associated operations and cleans up the agent process.

Press `A` on a selected entity to start an agent. A single configured agent starts immediately; multiple agents open a name-sorted selection list. The prompt includes the selected entity, its ancestors, direct children, and dependencies. Tasking also supplies an MCP server running the current executable with `tasking --root <project-root> mcp`, allowing the agent to call `tasking_pick_work` and the other Tasking tools.

## Release builds

Create versioned binaries for Linux, macOS, and Windows on amd64 and arm64:

```bash
scripts/release.sh v0.1.0
```

The script requires a clean Git working tree, disables CGO and VCS stamping, trims local paths, clears the linker build ID, and injects the requested version. Artifacts are written to `dist/v0.1.0` with a copy of the MIT license and a `SHA256SUMS` file covering the license and every binary. Verify the checksums and inspect the embedded version with:

```bash
cd dist/v0.1.0
sha256sum -c SHA256SUMS
./tasking_v0.1.0_linux_amd64 version
```

Set `PLATFORMS` to a space-separated list of Go `os/arch` pairs to build a subset. `DIST_DIR` changes the parent output directory.

## Development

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

### Locale file tool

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

See the product plan (`.tasking/documents/DOC-01MAC8TJ9VF5KXW9BJE899823Z.md`, the linked document of the «История проекта (PLAN)» epic; open it in the TUI documents screen or read it with the `tasking_document_get` MCP tool) for the implementation design, [`.tasking/entities`](.tasking/entities) for implementation progress, and [AGENTS.md](AGENTS.md) for contributor and automation guidance.

## License

Tasking is available under the [MIT License](LICENSE).
