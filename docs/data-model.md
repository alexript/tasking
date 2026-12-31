# Data model and storage format

## Data model

| Kind | Allowed parent | Allowed children | Dependencies |
|---|---|---|---|
| `epic` | none | stories | no |
| `story` | epic | tasks | no |
| `task` | story | subtasks, bugs | yes |
| `subtask` | task | none | yes |
| `bug` | task | none | yes |

IDs use `EPI-`, `STO-`, `TSK-`, `SUB-`, and `BUG-` prefixes followed by a ULID. An entity keeps its ID and filename when renamed or moved. Creating or moving an entity under a deleted or complete parent is rejected with an `invalid_parent` error, except for leaf work: creating a `subtask` or `bug` in a completed `task` succeeds and automatically reopens that task together with its completed story and epic (see Reopen below). The `tasking_create` and `tasking_move` tool descriptions repeat the allowed-parent rule so MCP agents can pick the right parent kind before calling.

Tasks, subtasks, and bugs have a `result` Markdown field for what changed, how the cause was addressed, and how the work was verified. It can be supplied through `tasking_create`, changed through `tasking_update`, or passed directly to `tasking_complete`. Completion uses a supplied result only to fill an empty stored value; an existing non-empty result is preserved and can be replaced explicitly through `tasking_update`. Existing entities without a result remain valid. The TUI Details panel renders a non-empty result as Markdown after the description, including after reopening.

A task, subtask, or bug is `ready` when it is open, not deleted, and all of its active dependencies are complete. Manual completion is rejected with `entity_blocked` while active dependencies are unfinished. It is `blocked` while an active dependency is incomplete. Completing all active children completes their ancestors and synchronizes their `completed_at` markers. Empty epics and stories remain incomplete, while a task without active children can be completed directly. The Details panel shows the `completed_at` timestamp when it is set.

Work selection supports `work.selection_mode: default` and `bugs-first`, changing ranking only while candidate filters and readiness remain identical.

- **Default ordering**: Keeps the standard priority, transitive/direct unblock impact, creation time, and ID ordering.
- **Bugs-first ordering**: Ranks every eligible bug before tasks and subtasks while retaining the default ordering within each group.
- **Where the mode appears**: `tasking_pick_work` reports `selection_mode` and `selection_group` in its reason, Ready Work shows them in details, and ACP `W` uses the same configured selection.
- **Changing the mode**: Use Settings with **Apply session** or **Save**, or pass `--work-selection-mode bugs-first` for one invocation.

Tasks, subtasks, and bugs also support symmetric `related_to` relations. The pair is stored once on the entity with the lexicographically smaller ID, while reverse lookup is derived from the index. Unlike `depends_on`, these relations never block completion or change readiness, hierarchy, or work selection. Linking is idempotent in either direction, and unlinking an absent pair is a no-op.

Similarity ranking uses corpus IDF weights and relation evidence to score candidates.

- **Weights and bonuses**: Corpus IDF weights for titles and descriptions make frequent template words contribute less than distinctive terms, and same-branch candidates retain a structural bonus over cross-epic matches.
- **Related Dice and shared neighbors**: Related Dice is enabled only when both entities have at least two distinct relations, while a single shared neighbor is shown as evidence but adds no score.
- **Assisted linking**: Use `min_score` around `0.45` only to generate candidates, review reasons and distinctive terms manually, and rerun the search after every added relation because the related-neighbor factor can change subsequent scores.

Reopen is an independent operation for every entity kind, including a task, story, or epic whose children are all complete.

- **Timestamps**: Reopening clears `completed_at` and sets nullable `reopened_at` to the current UTC timestamp, applying the same audit timestamp to every automatically reopened ancestor when a descendant is reopened.
- **Idempotency**: Repeating reopen on an open entity is a no-op.
- **Staying open**: An explicitly reopened container stays open when its existing children were completed before `reopened_at`, so new bugs and other child work can be added.
- **Completing again**: Later child completion or related structural lifecycle synchronization can complete a reopened container again, with `completed_at` later than the preserved `reopened_at`.
- **Visibility**: The TUI details panel shows the last reopen timestamp, and MCP entity views/resources include `reopened_at`.
- **Adding children to completed tasks**: Creating a subtask or bug in a completed task applies the same reopen semantics automatically: the task and its completed story and epic are reopened in one write under the project lock, `tasking_create` reports them under `reopened`, and already open ancestors stay untouched.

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

Files may be edited outside Tasking, and the TUI and MCP server watch entity files and reload external changes.

- **Watch resolution**: Watch events are resolved by file digest, not timestamps: a debounced snapshot that is behind the disk is re-read before it is applied, so the in-memory index and versions match the file contents regardless of event order or duplicate notifications.
- **Atomic writes and locking**: Writes use temporary files, synchronization, atomic rename, and a project lock whose waiting time is bounded by `lock.project_wait_seconds` (default 5 seconds); an expired wait returns a structured `lock_busy` error instead of blocking forever.
- **Edit conflict detection**: An edit form checks the original file version before saving, so an external update is reported instead of being overwritten silently.

The front matter parser rejects unknown fields, duplicate YAML keys, invalid identifiers, and unsupported schema versions. `tasking doctor` reports malformed entities, missing or invalid parents and dependencies, duplicate IDs, and dependency cycles.

### Linked documents

Every entity can have any number of Markdown documents for notes, specifications, and research. While the entity has linked documents, the Details panel shows their count next to the other metadata, and external document changes update it live through the file watcher. Press `o` on the main tree to list documents linked to the selected entity and preview one; Tab and Backtab switch focus between the list and the preview so the preview can be scrolled separately, and Enter opens its Markdown. Esc returns from the document to the list and then to the tree.

Entity descriptions and documents are rendered as Markdown, following the active theme and wrapping to the available panel width with normal scrolling on the rendered text.

- **Supported formatting**: Rendering includes headings, emphasis, lists, quotes, links, tables, inline code, and syntax-highlighted fenced code blocks.
- **Code highlighting**: Fenced code blocks are highlighted by Chroma with a palette derived from the active theme's semantic colors rather than external `monokai`/`pygments` colors.
- **Contrast and theme switching**: Each token role picks a semantic color that reaches WCAG contrast of at least 4.5:1 on the code background (`ContrastBackgroundColor`), falling back to the theme's primary text color, so code blocks stay readable across light, dark, and custom themes and when switching themes in one session.

Documents use stable `DOC-` identifiers and live in `.tasking/documents/<ID>.md`. Their front matter contains only document metadata and the stable `entity_id`; the body is arbitrary Markdown. Renaming or moving the entity preserves its documents. Documents do not appear in the entity tree, search, readiness, dependencies, `tasking_pick_work`, or parent completion rules. Deleting a document is soft: `deleted_at` is set and the file remains readable by ID.

