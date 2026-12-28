# Keyboard controls

Up and Down navigate trees and lists. In a closed drop-down, Up or Down opens the option list and moves the highlight once; the highlighted option is marked with `>`, and Enter confirms it. Left and Right scroll the main tree horizontally; a scrollbar on its bottom border shows the position. Space or a mouse click toggles a parent branch. Tab and Backtab move between form fields, Enter activates the selected item, and Esc closes the current screen or form. Ctrl-C quits the application. On non-main screens, `q` also quits when the focused control does not accept literal text input. When the footer is too narrow for every binding, it ends with `… ? all keys`; press `?` for the full list.

`?` also opens help from the regression screens (browser, plan viewer, run and summary, plan form, run history and run detail) whenever the focused control does not accept text input, and closing help returns to the screen it was opened from. While a regression screen is front, the status footer and help list its active bindings, and the run status bindings hide while a deleted plan keeps the run read-only.

Default actions on the main tree:

| Key | Action |
|---|---|
| `u` | Select parent |
| `n` | Select first child |
| `+` / `Ctrl+Right` | Expand the selected branch |
| `-` / `Ctrl+Left` | Collapse the selected branch |
| `[` / `]` | Shorten / grow the tree panel vertically and save the proportions |
| `d` | Select a dependency, preferring the first incomplete one; repeated presses cycle through the dependencies |
| `b` | Select first entity blocked by the current entity |
| `Insert` | Create an entity |
| `Enter` | Edit title, description, and priority; subtasks and bugs also expose Result required for completion |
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
| `l` | Browse business-logic sources by layer (built-in, personal, project); Enter opens personal and project files in the editor, built-in files read-only |

On the logic source screens, `Ctrl+S` saves the edited personal or project file (external changes since opening are reported, not overwritten), and `Ctrl+Shift+S` saves every dirty buffer with its expected version before one reload; an external conflict opens the same reload/overwrite/cancel choice and preserves the remaining edits. `Ctrl+Z` undoes an edit and `Ctrl+Y` redoes it, with an independent history for every open buffer. `Ctrl+G` opens a go-to-line form and accepts only an existing line number; Esc cancels. In the read-only viewer, `c` copies the file upward (built-in to personal, personal to project), and `C` copies the outline-selected or currently visible definition; both open the copy in the editor, and `Esc` steps back to the list or closes it. In the diff, `c` and `C` copy the whole file or the definition selected with `d` from the left layer to the right, including built-in to project. From the sources list, `d` opens load and runtime diagnostics; there `f` cycles the layer filter and `r` reloads the layers. From the list, viewer, or editor, `p` opens the domain primitive reference with a text filter and detailed signatures, descriptions, and examples. In the viewer, editor, reference, and diagnostics, `Alt+Left` and `Alt+Right` navigate back and forward through the last 32 logic locations, preserving source positions, the reference query, and the diagnostics filter. `x` opens a layer diff: `p` cycles layer pairs, `d` cycles the whole file and its definitions, and `n`/`N` moves between changes. `g` opens the active definition of the symbol at the cursor, including its originating layer and file. `Ctrl+P` quick-opens a file by fuzzy name across every layer. In the viewer and editor, Tab/Backtab cycle through open file tabs and mouse clicks select them; the active tab uses the theme highlight, unsaved tabs carry `*`, and tabs that do not fit are truncated with `…`. The binding is included in the contextual hints and help.
| `U` | Browse UX research resources (personas, scenarios, skills, baselines) with a fuzzy filter and previews |
| `A` | Open an ACP session for the selected entity |
| `P` | Open an ACP session for the whole project without entity context |
| `W` | Pick recommended work and open its ACP session with the selection reason, or show blocked candidates and their dependencies |
| `?` | Open help and active bindings |
| `q` | Quit |

![Tree navigation, ready work, and help](images/navigation.gif)

Epic groups appear above the permanent **Ungrouped** section in the main tree. `G` opens a group-name form, and `R` opens it for the selected group; both forms preserve the entered name on validation errors, reject empty and duplicate names, and leave state untouched on Cancel. `M` assigns the selected epic to any active group or **Ungrouped** without changing its ID or entity parent. `Delete` asks for confirmation with the number of assigned epics and moves them to **Ungrouped** when confirmed. `T` lists deleted groups separately from deleted entities; Enter, `r`, or a mouse click restores the selected group.

The `A`/`P`/`W` bindings and their footer hints are available only when at least one ACP agent is configured. Applying or saving Settings and external project-configuration changes update them immediately.

In the dependency editor, type to filter candidates, Enter or `a` adds the selected candidate, and `r` removes the selected current dependency. Down moves focus from the filter to the candidate list; Tab cycles between the filter, candidates, and current dependencies. In trash, Enter or `r` restores the selected entity. Search results open in the main tree with Enter. Tab/Backtab cycle between the query, filters, and results; Down moves from the query to filters, and Tab from the last filter reaches the results.

The search screen provides kind, state, children (with or without active children), parent, priority, creation/update/completion date-range, and deleted-entity filters; grouping by parent, kind, state, or priority; and sorting by relevance, priority, title, ID, creation date, update date, or dependency count. Date boundaries are inclusive RFC3339 timestamps, such as `2026-12-16T12:00:00Z`. Fuzzy matching covers IDs, titles, and Markdown descriptions, with exact ID matches ranked first.

The ready list contains only ready leaf entities of kind `task`, `subtask`, and `bug`. Parents with active children, completed, deleted, and blocked entities are omitted; a parent task with ready subtasks is represented by those subtasks. It uses the complete PickWork ranking, including priority and transitive/direct unblock impact. Up/Down and mouse selection update details; Enter opens the entity in the main tree. Local and watched external changes refresh the list and its ordering, and an empty state is shown when no work is ready.

`g` opens regression plans for the selected task, subtask, or bug; on an epic or story it shows a hint in the status line instead of opening the browser. Insert creates a plan and `e` edits it from the viewer. `v` toggles deleted plans in the browser, where deleted rows show a `deleted` marker and `u` restores the selected plan with its stored version so it reappears in the active list; the plan viewer offers the same `u` restore while a deleted plan is read-only. The plan form edits the ordered case list with `n`, Ctrl+D, Delete, and Ctrl+Up/Down while preserving existing case IDs; the shortcuts answer from the case list and from the form buttons, Tab moves focus from the last button to the case list, and Shift+Tab on the Title field moves it straight to the case list; Ctrl+P previews the Markdown draft. `r` starts a run, `p`/`f`/`b`/`s` set case results, and `n` advances through enabled cases to an editable Markdown summary. Ctrl+S records the run against the plan version captured at startup, preserves the draft on a version conflict, and refreshes the latest outcome in the browser and viewer. The plan viewer lists the full run history (date, overall status, and counts for every recorded run, newest first), and `h` opens the history screen where Enter reveals a stored run: its start and finish dates, the plan digest captured at record time, per-case results with notes, and the recorded summary. Runs are append-only: re-running a plan adds a new record and never modifies earlier ones.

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

