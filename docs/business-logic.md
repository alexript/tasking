# Business-logic sources

Tasking evaluates its domain rules — readiness, dependencies, relations, completion, hierarchy — in an embedded lisp interpreter ([zygomys](https://github.com/glycerine/zygomys), isolated behind `internal/logic`). The sources are plain text files that layers load on top of each other, so a project or a user can adjust the rules without rebuilding Tasking. TUI, CLI, and MCP read the same layers through the same application service and therefore always agree on the effective rules.

## Layers and override order

Three layers load from lowest to highest priority:

| Layer | Location | Editable |
|---|---|---|
| Built-in | Shipped inside the binary | Read-only |
| Personal | `$XDG_CONFIG_HOME/tasking/logic` (or `~/.config/tasking/logic`) | Editable |
| Project | `.tasking/logic` of the project, versioned with the repository | Editable |

Within a layer, files load in name order; within a file, definitions apply top to bottom. A definition reuses a name from a lower layer by overriding it: the **last occurrence in load order wins**, so a project definition beats a personal one, and a personal one beats the built-in one. A definition that loses its name stays in the source but no longer takes part in evaluation. If an upper layer is missing, empty, or does not define a particular name, the latest lower-layer occurrence remains active without an error or a placeholder.

`tasking logic list` prints every layer, file, and definition with the winning origin:

```text
layer: builtin
  file: readiness.lisp
    defn readinessRule (line 10) [overridden by personal/mine.lisp:2]
layer: personal
  file: mine.lisp
    defn readinessRule (line 2)
```

The command accepts `--root` like every other command, its output is deterministic, and it reports unreadable layer directories as `issue:` lines instead of failing.

`tasking logic show <file-or-definition>` prints source content with its layer and file. A `.lisp` argument prints every same-named file in deterministic layer order. A definition argument prints the file containing the active winning definition, including its kind and line, so shadowed occurrences are not selected accidentally. A missing argument, extra arguments, or an unknown target produces a clear error and a non-zero exit code.

## The dialect

The dialect is zygomys with a few differences from familiar lisps:

- Conditions use flat `cond` clauses: `(cond test then ... default)`. There is no `if` special form.
- There is no `'` shorthand; quote explicitly: `(quote x)`.
- Macros are defined with `defmac` (syntax-quote `^`, unquote `~`).
- `//` and `/* */` start comments; `;` is not a comment delimiter.
- Host primitive and function names use camelCase: a hyphen inside a symbol tokenizes as the minus operator.

## Capabilities and isolation

Logic runs in the zygomys sandbox with a restricted set of built-ins and host primitives:

- **Available built-ins:** safe core functions (arithmetic, comparisons, lists, arrays, hashes), string functions, and in-memory encoders. Tasking adds only the domain primitives from the host registry.
- **Excluded capabilities:** there are no network primitives, process execution, environment-variable access, reflection, `exit`, wall-clock functions, or random-number generators.
- **Disabled file access:** file functions such as `source`, `slurpf`, `writef`, `save`, `bload`, and `bsave` are unavailable. The special form `include` is also rejected before evaluation with `logic: include is disabled: filesystem access is not available`.

Calls to unavailable names produce ordinary undefined-symbol errors. Only the host reads logic sources, in the documented layer order.

`gensym` is available for macro expansion and generates symbols from interpreter-local state; rule results must depend on hook arguments and host snapshots rather than generated symbol names. Host timestamps are supplied in entity snapshots; lisp code cannot obtain the current time itself.

## Host primitives and hook points

The host exposes domain primitives to lisp (entity snapshots, dependency graph walks, kind tables) and recognizes rule hooks named `<domain>Rule`. When no loaded layer defines a hook, the built-in Go rule applies unchanged, so behavior never depends on the presence of an override. The authoritative description of every primitive and hook — signature, argument and result types, permitted values, example call — is generated from the host registry in `internal/logic` and is covered by comparison tests, so it cannot drift away from the code. The TUI reference screen renders the same registry.

The recognized hook points:

| Hook | Arguments | Result |
|---|---|---|
| `readinessRule` | `id` | one of `open`, `ready`, `blocked`, `done`, `deleted` |
| `dependencyClassRule` | `id`, `dependencyID` | `self`, `missing`, `invalid_type`, `cycle`, `hidden`, `ok` |
| `relationClassRule` | `id`, `relatedID` | `missing`, `self`, `invalid_type`, `deleted`, `already_linked`, `ok` |
| `completionClassRule` | `id` | `missing`, `hidden`, `container`, `blocked`, `result_required`, `already_done`, `ok` |
| `reopenRule` | `id` | list of entity IDs to reopen, or an empty list |
| `parentClassRule` | `childID`, `parentID` | `missing`, `ok`, `epic_parent`, `parent_required`, `wrong_kind`, `own_parent` |
| `parentAvailabilityRule` | `parentID` | `ok`, `deleted_parent`, `done_parent` |
| `parentForCreationRule` | `parentID`, `childKind` | `ok`, `reopen`, `deleted_parent`, `done_parent` |
| `moveClassRule` | `id`, `parentID` | `missing`, `ok`, `epic_parent`, `parent_required`, `own_parent` |
| `renameRule` | `title` | `ok`, `title_required` |
| `entityIssueCodesRule` | `id` | list of storage issue codes |

Any other result is an error that rejects the operation being validated, and the error names the hook. When no loaded layer defines a hook, the built-in Go rule applies unchanged, so behavior never depends on the presence of an override.

Hook points and other layer definitions have different override contracts:

- **Hook points:** the contract-bound extension surface. A rule override adjusts the policy on top of the host primitives without reimplementing the graph walks.
- **Other definitions:** every other definition of a layer — helper functions and compositions such as `dependencyIssueCodes` or `logicAppend` — is fully overridable by name and carries no call contract. A higher layer may redefine it for its own rules, and nothing outside the layer calls it.
- **Authoritative hook description:** the authoritative description of every hook — arguments, permitted results, error contract — is generated from the hook point manifest in the host registry (`internal/logic`), which comparison tests keep in sync with the code.

## Extending a rule

To change a rule for one project, add a `.lisp` file to `.tasking/logic` (or to the personal layer for all your projects) and define the hook. For example, copy the built-in `readiness.lisp` into the personal layer (press `c` on it in the TUI) and adjust the composition — this is the exact built-in policy, ready for edits:

```lisp
// ~/.config/tasking/logic/readiness.lisp
(defn readinessRule [id]
  (cond (entityHidden id) "deleted"
        (entityDone id) "done"
        (> (entityBlockedCount id) 0) "blocked"
        (> (entityActiveChildCount id) 0) "open"
        "ready"))
```

The built-in rule composes host primitives, so an override adjusts the policy without reimplementing the graph: swap two clauses, add another primitive-based test, or fall back to `"ready"` earlier. The permitted result values are fixed — anything outside `open`/`ready`/`blocked`/`done`/`deleted` is an error that rejects the evaluation.

For a project-only override, create `.tasking/logic/readiness.lisp` (in the TUI, use `n` and select the project layer). This working example keeps dependency blocking but treats every active child as ready instead of returning `open`:

```lisp
// .tasking/logic/readiness.lisp
(defn readinessRule [id]
  (cond (entityHidden id) "deleted"
        (entityDone id) "done"
        (> (entityBlockedCount id) 0) "blocked"
        "ready"))
```

Because the last occurrence in load order wins, this project definition replaces both the personal and built-in definitions with the same name; all other definitions continue to work. Use `tasking logic validate` to check the syntax and every active hook contract before relying on the override. A personal file with the same name at `$XDG_CONFIG_HOME/tasking/logic/readiness.lisp` overrides only the built-in rule when no project definition exists.

Changes take effect after a reload (`r` in the TUI) and automatically after a successful editor save; no rebuild is required. External edits are picked up only by the explicit reload action—there is no filesystem watcher or debounce for logic layers. `tasking logic reload` invokes the same application service, prints loaded file and definition counts with any diagnostics, and exits non-zero when the reload reports errors.

## Execution limits

One evaluation is bounded by `logic.Limits`:

| Limit | Default | Configuration key |
|---|---|---|
| Call timeout | 2000 ms | `logic.limits.call_timeout_ms` |
| Function calls per evaluation | 1 000 000 | `logic.limits.max_steps` |
| Call nesting depth | 500 | `logic.limits.max_depth` |
| Heap growth per evaluation | 64 MiB | `logic.limits.max_memory_bytes` |

Configuration follows the standard precedence (built-in defaults, system, user, project `.tasking/config.yaml`, CLI flags, session); a zero value disables that limit.

A breach returns `*logic.LimitError`, whose `Error()` is the human-readable `Message` and whose `Kind` identifies the failed bound:

| `Kind` | Message |
|---|---|
| `steps` | `logic: step limit exceeded (<max_steps> steps)` |
| `depth` | `logic: call depth limit exceeded (<max_depth>)` |
| `memory` | `logic: memory limit exceeded (<max_memory_bytes> bytes)` |
| `timeout` | `logic: call timed out after <configured duration>` |

Because an embedded interpreter cannot be interrupted from outside, a timed-out evaluation keeps running in the background: the engine is then marked tainted and every further operation fails fast until the layers are reloaded into a fresh engine. This tainting applies after every limit kind. Subsequent operations return `logic: engine is exhausted after an execution limit breach; reload the logic layers`. In the TUI, use `r`; the CLI validates a fresh engine on the next invocation.

## Diagnostics

Logic load problems and runtime diagnostics are collected in a shared journal:

- **Load collection:** load problems (an unreadable layer directory, a syntax error in one file) are collected per layer and file with position and reason. On the initial load, a broken file is skipped so lower-layer definitions keep working.
- **Reload behavior:** on a later reload, any load error keeps the previous consistent engine, loaded sources, and runtime diagnostics active while exposing the new load issues. Fixing the source and retrying replaces the engine atomically and clears the old runtime entries.
- **TUI reload and diagnostics screen:** the TUI reload (`r`) reports the loaded file and definition counts, the error count, and any change of the active hook set in the status line. The diagnostics screen (`d` in the sources list) shows load and runtime entries with severity, category, layer, source, position, and message; its layer filter and reload action update the table from the same journal.
- **Shared journal:** TUI, CLI, and MCP share this journal through the application service, so every interface shows the same errors.
- **CLI validation:** `tasking logic validate` additionally calls every active hook on a fixed entity snapshot and checks its argument evaluation, result type, and permitted values. Diagnostics name the layer, file, and position, and any error makes the command exit non-zero.

## Screens and keys

![Logic source viewer, editor, rename and delete confirmations, diagnostics, and hook-point reference](images/logic.gif)

From the main screen, `l` opens the logic sources browser:

| Key | Where | Action |
|---|---|---|
| `l` | Main screen | Open the logic sources browser |
| `n` | Sources list | Create a new source file: choose the layer, name, and an empty or hook-stub template |
| `R` | Sources list | Rename the selected personal or project source file: enter the new name in the form, then confirm in the modal dialog; Cancel is focused by default, Esc or Cancel changes nothing |
| `D` | Sources list | Delete the selected personal or project source file after modal confirmation; Cancel is focused by default, Esc or Cancel changes nothing |
| `/` | Sources list | Search occurrences across every layer; Ctrl+D restricts results to definition and hook-point names; Enter jumps to the match in the viewer or editor |
| `Ctrl-P` | Sources list, viewer, editor | Quick-open a file by fuzzy name across every layer; Enter opens the selected file |
| `d` | Sources list | Open logic diagnostics; `f` cycles the layer filter, `r` reloads the layers and refreshes the entries, Enter opens the source location (personal in the editor, other layers in the viewer) |
| `p` | Sources list, viewer, editor | Open the domain primitive and hook-point reference; type to filter by name, signature, description, or example. Hook details show the call and error contract, permitted results, replace mode, and active definition layer/file/line. Enter opens the active hook definition or the first source usage of a primitive; Esc returns to the screen that opened the reference |
| `Enter` | Sources list | Open the file: personal and project files in the editor, built-in files read-only |
| `o` | File viewer, editor | Toggle the definitions outline; `Enter` on an entry jumps to its line |
| `Tab` / `Backtab` | File viewer, editor | Cycle through open file tabs; the active tab is highlighted, unsaved files carry `*`, and overflow ends with `…` |
| `x` | Sources list, viewer, editor | Open a layer diff; `p` cycles layer pairs, `d` cycles whole file/definitions, `n`/`N` navigates changes |
| `c` | File viewer, diff | Copy the whole file to the upper layer and, from the viewer, open the copy in the editor; in a diff, copy from the left layer to the right |
| `C` | File viewer, diff | Copy one definition to the same target, preserving other definitions in an existing target file; the viewer uses the outline selection or the definition at the visible position, while the diff uses the definition selected with `d` |
| `r` | Sources list, viewer, editor | Reload the layers and report the outcome |
| `Ctrl-S` | Editor | Save the file (atomic write, expected-version lock) |
| `Ctrl-Shift-S` | Sources list, viewer, editor | Save every dirty buffer with its expected version; clean buffers are skipped and layers reload once. An external conflict opens reload/overwrite/cancel for that file and preserves the other unsaved edits |
| `Ctrl-G` | Editor | Go to a line; accepts only an existing line number, Esc cancels |
| `g` | File viewer, editor | Go to the active definition of the symbol at the cursor (or first call on the visible line), including its layer and file |
| `Alt+Left` / `Alt+Right` | Viewer, editor, reference, diagnostics | Go back / forward through the last 32 logic locations, preserving the file, cursor or scroll position, reference query, and diagnostics layer filter |
| `Esc` | Every logic screen | Back to the previous screen; from the list, back to the main screen. From the editor with unsaved edits, Esc asks before discarding |

File operations go through the shared application service (`CreateLogicSource`, `CopyLogicSource`, `CopyLogicDefinition`, `SaveLogicSource`, `RenameLogicSource`, `DeleteLogicSource`) and validate both file names and definition names inside the target layer before anything is written.

- **File name conflicts:** on create, copy, and rename these conflicts are create-only and never overwrite an existing file. The service returns a typed `LogicSourceConflictError` whose message names the file and layer (`logic: file "<name>" already exists in the <layer> layer`) while unwrapping to `storage.ResourceConflict`/`storage.ErrVersionConflict` for programmatic callers.
- **Definition name conflicts:** duplicates inside one layer are rejected on file creation (including hook-stub templates), file copy, and definition copy. If another file in the same layer already defines a definition name being added, the operation fails with an explanation naming the definition, layer, and existing file (`logic: definition "<name>" already exists in the <layer> layer (defined in file "<file>")`) and writes nothing.
- **Cross-layer overrides:** personal over built-in, and project over personal or built-in, are unaffected — only duplicates within a single layer are conflicts.
- **Rejected TUI forms:** in the TUI, rejected create and rename forms stay open with the typed name preserved, paint the name label in the Error color until the name is edited, and show the explanation in the status line.
- **Reload after writes:** after every successful file write, copy, save, rename, or delete, the service reloads the logic layers and diagnostics journal (`refreshLogicDiagnostics`). A clean reload replaces the active engine and hook set atomically, while a failed reload keeps the previous consistent engine and exposes the load issues in `LogicDiagnostics()` and on the TUI diagnostics screen (`d`). Renaming a broken file moves its diagnostics entry to the new name, and deleting a broken file removes its entry.
- **Git-friendly files:** project files stay Git-friendly. Writes are atomic with LF line endings and exact content bytes, untouched files are never rewritten, and `.tasking/logic` contains only clean `.lisp` files with deterministic name-sorted load and listing order.

The personal and project layers are editable in the TUI, while built-in sources ship inside the binary, open in the read-only viewer, and reject both rename and delete with a read-only status message (`logic: layer ... is not writable` at the service boundary, and the localized read-only message before any dialog in the TUI). Only file rows can be renamed or deleted — selecting a layer header does nothing.

- **Renaming (`R`):** opens a prefilled name form that requires a non-empty bare `.lisp` file name. `.lisp` is appended automatically when omitted, and path separators or an unchanged name are rejected. Submitting the form opens a confirmation modal before anything is written to disk.
- **Rename conflicts and result:** rename never overwrites an existing target file — a name conflict is reported as an error without changing either file. After a confirmed rename the open buffer (including its unsaved edits, cursor position, and saved-version state) moves to the new name, the layers' diagnostics refresh, the source list selects the new name, and the session state is updated.
- **Deleting (`D`):** opens a modal confirmation that names the file and its layer; only after confirmation is the file removed atomically. Any open buffer for that file (even with unsaved edits) is closed, removed from restored session state, and dropped from the tab bar, and list selection moves to a neighboring file row rather than a layer header.
- **Before confirmation:** until confirmation (and on Cancel or Esc) the file on disk and every open buffer stay unchanged.

Viewer and editor highlight lisp tokens with the semantic colors of the active Tasking theme using a dedicated zygomys Chroma lexer (`internal/tui/lisp_lexer.go`) rather than a Common Lisp lexer:

- **Comments:** `//` and `/* ... */` comments are entirely Muted, even when they contain keywords, quotes, or `;`.
- **Strings:** quoted strings with escapes (an unterminated string stops at the end of its line) and backtick strings are Highlight.
- **Numbers and keywords:** numbers are SecondaryTextColor; zygomys keywords/constants and `and`/`or`/`not` are Accent.
- **Delimiters and identifiers:** brackets and operators are GraphicsColor, and plain identifiers use PrimaryTextColor.

In the editor, text inside an active selection keeps the selection foreground and background so syntax colors never reduce selection contrast. An unsaved buffer is marked `*`; discarding it requires confirmation, and Cancel or Esc in the confirmation keeps both the edits and the file unchanged.

- **Layer reloads:** reloading the layers refreshes clean open buffers and the visible viewer through the UI event loop, marking externally changed content with `[external update]`; an unsaved editor buffer keeps its edits.
- **Saving:** saving writes exactly the buffer content (LF, no reformatting, atomic temp+rename+fsync). An external modification of the file is reported as a version conflict and asks whether to reload the external version, explicitly overwrite it with local edits, or cancel without changing either version, so project files stay clean under version control.
- **Pre-save check:** before writing, the source is checked in an isolated interpreter. A parse or load error blocks the save and reports the layer, file, position, and reason while preserving both the dirty buffer and the on-disk file.
- **Buffer limit:** at most 16 source buffers stay open. Opening another file evicts the oldest unchanged buffer with a status notice, while every dirty buffer is preserved; if all 16 buffers have unsaved edits, the new file is rejected with an explanatory error.
- **File size limit:** each source file is limited to 1 MiB. An oversized file is skipped with a layer/file diagnostic while other layers keep working, and saving or copying content beyond that limit is rejected before writing.

Open buffers, dirty local content, and cursor line and column (or viewer scroll) positions are restored from XDG state after a restart. Clean buffers are reread from disk; dirty buffers keep the local text and their saved-version digest, so an external change made while Tasking was closed is marked and still requires reload, explicit overwrite, or cancel on the next save.
