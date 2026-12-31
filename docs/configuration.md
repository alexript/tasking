# Configuration

Configuration is merged from lowest to highest priority:

1. Built-in defaults.
2. System files at `tasking/config.yaml` under the directories in `XDG_CONFIG_DIRS` (normally `/etc/xdg/tasking/config.yaml`; on Windows, `%ProgramData%\tasking\config.yaml`).
3. User configuration at `$XDG_CONFIG_HOME/tasking/config.yaml`, or `$HOME/.config/tasking/config.yaml`.
4. Project overrides in `.tasking/config.yaml`.
5. Command-line values for the current invocation.
6. Temporary session values.

Project configuration requires `schema_version: 1`; missing or unsupported versions are rejected, and Tasking writes the field when creating the file. Project overrides can change presentation, search, key bindings, and ACP agents for everyone using the repository.

- **Settings screen:** the settings screen displays effective values and their sources, saves to the user or project layer, and resets individual project keys to their inherited values.
- **Apply session:** **Apply session** applies changes temporarily without writing configuration files and marks the status message as temporary.
- **Scrollbars:** `scrollbars` (default `true`) controls vertical scrollbar indicators on overflowing panes and on multi-line text fields that exceed their visible height; scrolling itself keeps working when `scrollbars` is `false`.

![Settings screen: switch theme and language, then save](images/settings.gif)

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
logic:
    limits:
        call_timeout_ms: 2000
        max_steps: 1000000
        max_depth: 500
        max_memory_bytes: 67108864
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

## Automatic Git commits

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

Custom templates are available for `create`, `update`, `move`, `complete`, `reopen`, `delete`, `restore`, `dependencies`, `document.create`, `document.update`, `document.delete`, `config`, `ux.update`, `ux.save_baseline`, `ux.update_baseline`, and `batch`.

- **Template engine and fields:** templates use Go `text/template` with typed fields `.Operation`, `.Kind`, `.ID`, `.Title`, `.Paths`, `.Count`, `.ChangeSummary`, `.EntityIDs`, `.DocumentIDs`, and `.Resources`.
- **Validation:** unknown fields, invalid syntax, empty output, and custom subjects longer than 72 Unicode characters are rejected before saving.
- **Settings preview:** the Settings preview shows the selected operation and whether its template comes from a default, configuration layer, or editor.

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

When auto-commit is enabled and the project belongs to a Git worktree, each successful entity or related-document mutation creates one commit with the exact canonical Markdown paths from that service call, including automatic parent completion.

- **Document messages:** document messages include both DOC-ID and entity_id.
- **Project Settings commits:** Project Settings Save and Reset create a config commit listing changed keys without their values; user XDG configuration is excluded.
- **UX-related paths:** Tasking-managed edits under `.tasking/ux/personas`, `.tasking/ux/scenarios`, `.tasking/ux/baselines`, and `.agents/skills/ux-researcher` use the same project-scoped write decorator. Saving a UX baseline creates one `ux.save_baseline` commit containing its JSON, Markdown, and embedded snapshots.

No-op and read-only calls create no commits. CLI and temporary session overrides, user XDG configuration, XDG state, isolated UX projects, and UX run reports are never added to source-project commits. A disabling project change receives the final commit and subsequent mutations stop committing after the effective configuration reloads. Nested project paths are translated relative to the worktree, and ignored new resources are skipped by the path policy.

Commits use low-level Git objects derived from HEAD.

- **Index lock and synchronization:** Tasking honors native `index.lock` before creating a commit and atomically synchronizes only committed paths whose stage-0 index entries matched the old HEAD and whose worktree content matches the new canonical blob.
- **Serialized index writes:** the index write is serialized across Tasking processes by the repository lock, rebuilt from the current on-disk index, and retried with a compare-and-swap check when the file moves between read and write. Entries committed by other processes are never dropped, and the index never contradicts HEAD or the worktree.
- **Preserved entries:** staged changes to those paths, unmerged entries, other staged/unstaged/untracked files, and other linked-worktree indexes are preserved.
- **Unsupported index formats:** unsupported index versions, flags, or optional extensions remain byte-identical and produce a typed `git index update failed` error instead of a lossy rewrite.
- **Tree no-op:** a tree no-op never infers stale state from HEAD's parent — deliberately staged parent versions are preserved, and stale post-failure state returns an explicit conflict without another commit.
- **Scope and push:** Tasking does not push; publishing commits remains an explicit user operation. Without a Git worktree the integration is a no-op. Effective Git values and their sources are shown in Settings and Diagnostics.

## Entity and search defaults

`default_priority` controls the initial priority in the entity creation form. Every kind defaults to `20` and can be changed independently in the settings dialog or in any configuration layer. Values must be non-negative integers.

`lock.project_wait_seconds` bounds how long a write waits for the project lock before failing. The default is `5` seconds; `0` keeps waiting until the caller cancels. Every configuration layer accepts the key, and `--project-lock-wait <seconds>` overrides it for one invocation. When the wait expires, the operation is rejected with the structured `lock_busy` error, whose `action` field tells the agent to wait for the current holder and retry; cancelling the caller's context still cancels the wait.

`logic.limits` bounds the embedded business-logic interpreter (see the development chapter). `call_timeout_ms` (default `2000`) caps one evaluation; `max_steps` (default `1000000`) caps the number of function invocations; `max_depth` (default `500`) caps call nesting; `max_memory_bytes` (default `67108864`) caps heap growth during one evaluation. A `0` disables the limit, negative values are rejected. When a limit is exceeded, the evaluation fails with a typed limit error and the engine refuses further evaluations until the logic layers are reloaded.

`search.sort`, `search.group`, and `search.limit` control the initial TUI search view. The MCP `tasking_search` tool inherits the configured limit; its optional `limit` argument overrides it, and `0` disables the limit. Sort and group values are validated in the settings dialog.

## Interface language

Tasking supports English (`en-US`), Russian (`ru-RU`), French (`fr-FR`), German (`de-DE`), Italian (`it-IT`), Spanish (`es-ES`), Japanese (`ja-JP`), Traditional Chinese (`zh-TW`), and Korean (`ko-KR`). Select **Language** on the settings screen and use **Save** for the user or project layer, or **Apply session** for a temporary change. The open TUI is translated immediately.

Set `locale` in any configuration layer or use the current-invocation flag:

```bash
tasking --locale ru-RU
tasking doctor --locale fr-CA
```

Without an explicit setting, Tasking checks `LC_ALL`, `LC_MESSAGES`, and `LANG`, then falls back to `en-US`. Language-only and regional forms are normalized, including `en_GB.UTF-8` → `en-US`, `ru_RU.UTF-8` → `ru-RU`, and `zh-Hant-HK` → `zh-TW`. Unsupported system locales fall back to English. An unsupported locale explicitly set in configuration or on the command line returns an error. Translation catalogs are embedded in the executable; missing catalog entries fall back to English while entity IDs, action IDs, configuration keys, and MCP error codes remain stable.

## Color themes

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
button-background: "#181824"
button-text: "#f0d080"
button-disabled-text: "#9090a8"
```

`name` is required and is the value saved in `theme`; `label` is optional display text. Colors accept `#rrggbb` values and color names supported by tcell. Omitted fields inherit the corresponding `default` value.

- **Theme mapping:** the first eleven fields map to `tview.Theme`; `accent`, `muted`, `highlight`, and `error` control headings and groups, secondary dependency text, status and search highlighting, and error messages respectively.
- **Button colors:** `button-background`, `button-text`, and `button-disabled-text` style inactive, active, and disabled buttons in forms and dialogs. They inherit the default values (the primitive background with the highlight text, muted disabled text).

Custom themes are validated for text contrast at load time, not merely advised. Every custom theme file must reach a WCAG 2.1 contrast ratio of at least **4.5:1** on the 16 foreground/background pairs below (computed from relative sRGB luminance, threshold `minTextContrastRatio = 4.5` in `internal/theme/contrast.go` — the same list and ratio function that `TestBuiltinControlContrast` enforces for all built-in themes).

- **When validation runs:** validation runs in `loadFile` **after applying all YAML overrides onto the `default` theme**. Every omitted YAML field inherits `default`, and that inherited value is checked too.
- **Why inherited values matter:** this catches common mistakes such as setting `primary-text` or a light `highlight` on a pale `contrast-background` without also checking inherited defaults or `inverse-text`.
- **Pair mapping note:** `text/secondary` checks `secondary-text`, not `contrast-secondary-text`.

| Pair name in diagnostics | Foreground YAML field | Background YAML field | Where it is used |
|---|---|---|---|
| `label` | `muted` | `primitive-background` | Field labels, separators, muted labels |
| `text/plain` | `primary-text` | `primitive-background` | Plain text on panels |
| `text/secondary` | `secondary-text` | `primitive-background` | Secondary text on panels |
| `accent/data` | `accent` | `primitive-background` | Accent headings and group text |
| `graphics/kind` | `graphics` | `primitive-background` | Kind/graphics accents |
| `tertiary/text` | `tertiary-text` | `primitive-background` | Tertiary hints and labels |
| `field/display` | `primary-text` | `contrast-background` | Input fields, drop-downs, checkboxes, code blocks |
| `dropdown/options` | `primary-text` | `more-contrast-background` | Open drop-down option lists |
| `selection/row` | `primitive-background` | `primary-text` | Selected tree/list row (inverted foreground on primary text) |
| `button/activated` | `primitive-background` | `highlight` | Focused/active button label |
| `status` | `highlight` | `primitive-background` | Status line and search highlight text |
| `error` | `error` | `primitive-background` | Error messages and error labels |
| `button/unselected` | `button-text` | `button-background` | Unfocused buttons |
| `button/disabled` | `button-disabled-text` | `button-background` | Disabled buttons |
| `button/standalone-focus` | `inverse-text` | `primary-text` | Inverse standalone focus highlight |
| `focus/marker` | `highlight` | `contrast-background` | Focus bars (`┃`) and inline code accents on field background |

Low-contrast pairs are deduplicated and reported together in the load error:

- **Deduplication:** when several role names resolve to the same color pair, failures are deduplicated by the unordered hex color pair (minimum/maximum of `Color.Hex()`) and reported once, keeping the first pair's name from the list order above. Only pairs with `ratio < 4.5` are listed.
- **Diagnostic format:** the diagnostic text for each failing pair is `<pair>: fg=#rrggbb on bg=#rrggbb ratio=X.XX (need >=4.5)` (ratios rounded to two decimals). All failing pairs are joined with `; ` into the load error `theme <name> (<path>) low contrast text pairs: <first>; <second>; ...`, where `<path>` is the concrete theme YAML file path.
- **Whole-load failure:** loading any custom theme file with a failure makes `theme.Load` fail as a whole (`LoadCustom` returns the error rather than a partial registry). The application does not start partially with some custom themes loaded.

- Interactive TUI startup (`NewWithOptions`) survives this error: it falls back to `theme.Builtins()` plus the built-in `default` theme for the initial session and displays the exact load error in the status line (`app.setError`/`themeErr`). None of the custom themes from the failed load appear in the selector, including valid sibling files from the same directory, until the offending YAML is fixed and Tasking is restarted. This fallback is separate from a `theme` config value that names an unknown theme — that case reports its own unknown-theme error and selects `default` inside the built-in registry.
- UX research sessions and fixtures (`NewUXApp` / `loadUXFixtureConfig`) do not silently fall back: loading fixture or custom theme files with a low-contrast failure returns an error (`load UX fixture themes: ...`), so a theme scenario never records screenshots in a different palette than it requested. Keep custom themes used in scenario fixtures passing the 16 pairs above.

When a custom theme passes validation, Markdown fenced code blocks also follow it: code syntax highlighting builds its Chroma palette from the theme's semantic colors (`accent`, `highlight`, `secondary-text`, `muted`, `error`, `graphics`, `primary-text`) by picking the first candidate of each role that reaches at least 4.5:1 on `contrast-background` (falling back to `primary-text`), rather than fixed external `monokai`/`pygments` colors.

For layout reference, theme background and accent fields apply to dialog and form surfaces as follows:

- **Surfaces:** `contrast-background` is used behind input fields, drop-downs, and checkboxes. `button-background` is the inactive button surface, kept distinct from the field background so buttons read as buttons before they are focused. `more-contrast-background` is used for focused drop-down/editing surfaces and the selected tree row.
- **Dialog form fields:** in dialog forms the field background covers only the editing area. Labels and the space right of width-limited fields stay on the form background, a thin `muted` separator marks where the editing area begins, and the focused field is framed with `highlight` bars on both sides.
- **Drop-down fields:** drop-down fields stretch their editing area over the full row. Their `muted` indicator sits in the reserved cell right after the editing area and turns `highlight` while the field is focused, in place of the right bar.

When the terminal cannot render colors — `NO_COLOR` is set in the environment, or the terminal reports no color support — the interface falls back to the terminal default colors and the configured theme is not applied. Tasking shows a warning in the status line at startup instead of changing the appearance silently; unset `NO_COLOR` (or run `env -u NO_COLOR tasking`) to restore the theme. A configured theme name that no longer resolves (for example, after a custom theme file was removed) reports an unknown-theme error and falls back to the `default` theme.

Nerd Font modes are `auto`, `never`, and `always`; `auto` enables icons when `NERDFONT=1`. With Nerd Font enabled, Tasking uses a centralized set of icons for entity kinds, states, actions, panels, dialogs, documents, search, settings, help, and ACP, plus rounded panel corners. With `never`, the existing text markers, standard symbols, and rectangular borders are fully restored. Changes through **Apply session** or **Save** update the open interface immediately.

Key overrides accept a single character, a tcell key name such as `Delete`, or a list of either. Every action must retain at least one binding, and conflicting keys are rejected.

- **Main-screen hotkeys:** registered hotkeys are scoped to the main screen. They react no matter which panel received a mouse click, and they stay available while scrolling the details or dependencies panels.
- **Other screens and inputs:** other screens, forms, and dialogs own their keys through their own input captures. Text inputs always receive their literal characters, `Esc` closes the active screen or dialog, and `Ctrl-C` always quits.

The configurable action IDs are `application.quit`, `navigation.parent`, `navigation.child`, `navigation.expand`, `navigation.collapse`, `layout.tree-narrower`, `layout.tree-wider`, `navigation.dependency`, `navigation.blocked`, `entity.create`, `entity.edit`, `entity.move`, `entity.dependencies`, `entity.toggle-complete`, `entity.delete`, `entity.trash`, `search.open`, `settings.open`, `diagnostics.open`, `document.list`, `help.open`, `agent.open`, `agent.project`, `agent.pick-work`, and `work.ready`.

Do not put credentials or tokens in `.tasking/config.yaml`. Literal values under keys whose names suggest secrets are rejected, including keys ending in `_env`; recognizable credential formats are rejected under any key. Use an exact `$NAME` or `${NAME}` environment reference instead, for example `GITHUB_TOKEN: $GITHUB_TOKEN`. Ordinary non-sensitive environment values remain allowed. Command-line and session changes are not written to configuration files.

The selected entity, expanded and collapsed branches, panel proportions, and open logic buffers with cursor positions and dirty local content are stored per project under `$XDG_STATE_HOME/tasking/projects`, or `$HOME/.local/state/tasking/projects`, rather than in the repository.

Epic group definitions and memberships are stored separately in XDG state:

- **Group definitions:** shared between the user's projects and stored as `$XDG_STATE_HOME/tasking/groups/groups/<GRP-ID>.json`.
- **Memberships:** project-specific and stored as `$XDG_STATE_HOME/tasking/groups/memberships/<SHA-256-project-root>.json`.
- **Base directory fallback:** without `XDG_STATE_HOME`, both use `$HOME/.local/state/tasking/groups` as the base.
- **Isolation from project data:** group names, memberships, tombstones, and expansion state never become project entities or configuration. They do not appear in `.tasking`, alter entity Markdown, or create project Git commits.
- **Default section and IDs:** new epics start in **Ungrouped**; assigning, moving, deleting, or restoring a group preserves every entity ID and its stored parent.

UX runs are stored under the same project-specific directory as deterministic ZIP archives in `ux/runs/<report-id>.zip`, built with the Go standard library `archive/zip` and `compress/flate` (BSD-licensed stdlib, no cgo and no external archivers).

- **Archive contents:** each archive contains sorted entries `report.json`, `report.md`, `steps.jsonl`, `events.jsonl`, relative `screens/*.json` evidence protected by SHA-256, and a `manifest.json` (schema 1) listing every file's relative path, size, and SHA-256 checksums. Entries carry fixed timestamps and mode 0644 so the same report always produces identical archive bytes.
- **Atomic publication:** the archive is written to a temporary file, read back and verified against the manifest, then published with an atomic rename. A corrupt or incomplete archive never replaces the previous result, and re-saving an unchanged report leaves the archive untouched.
- **Reading and validation:** reading supports both ZIP archives and uncompressed `ux/runs/<report-id>` directories written by earlier versions. Absolute paths, `..`, backslashes, directory and symlink entries (zip-slip) are rejected, and entry count, entry size, and total unpacked size are limited. An unknown manifest schema or hash mismatch returns a structured error instead of partial data.
- **Isolated session projects:** each session uses an isolated temporary project and removes it at finish, timeout, cancellation, or server shutdown. User configuration is read-only during research; project-setting writes affect only that temporary project.
- **Deterministic configuration base:** every UX session starts from a deterministic configuration base — built-in defaults (`theme: default`, default priorities and search settings) with `nerdfont: never` and the session `locale` pinned — rather than the host or MCP server's user/project configuration. Scenario `fixture.configuration` user and project layers apply on top of that base.

Versioned baselines are stored explicitly in `.tasking/ux/baselines`, separate from XDG runs.

