# Features

- Fixed hierarchy: epic → story → task → subtask or bug.
- Stable, type-prefixed ULID identifiers that survive renames and moves.
- User-scoped epic groups with a permanent **Ungrouped** section, per-project memberships, soft deletion, and persistent keyboard and mouse workflows.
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
- Deterministic next-work recommendations through `tasking_pick_work` and a ready task/subtask/bug list in the TUI.
- External ACP agents with streaming output, cancellation, filesystem and terminal permission prompts, and Tasking MCP access.
- A built-in UX researcher: personas, scenarios, isolated TUI sessions with evidence-backed findings, deterministic replay, and versioned baselines, managed from the UX resources browser.

![Entity lifecycle: create, switch kind, group, delete, and restore](images/entity-lifecycle.gif)

![Regression plans: create a plan, arrange cases, run it, and save the summary](images/regression-plans.gif)

![UX resources: browse, fuzzy-search, and preview personas and scenarios without YAML noise](images/ux-resources.gif)

