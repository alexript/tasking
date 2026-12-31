# MCP server

Start an MCP server over stdio:

```bash
tasking --root /absolute/path/to/project mcp
```

## Storage compatibility and MCP restart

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

## Concurrent MCP processes

Several Tasking processes, including independent MCP servers over the same project, serialize all writes with a project lock.

- **Lock wait:** The wait is bounded by `lock.project_wait_seconds`. When the lock is busy longer than the configured wait, the tool returns `lock_busy` with a retry hint instead of blocking.
- **Optimistic concurrency:** To avoid a lost update, read the entity first and pass its `version` back as `expected_version`. A competing writer rejects the stale write with structured `version_conflict`, after which the caller reads a fresh version and retries. Updates without `expected_version` are last-write-wins.
- **Read consistency:** MCP reads reload storage from disk before responding, so one process observes another process's completed writes immediately.
- **Cross-process consistency:** `tasking_validate`, `tasking_tree`, and `tasking_search` stay consistent across processes because every write is atomic and the in-memory index is reconciled with the disk by file digest.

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

A long-running MCP process keeps serving the code it was built from. `tasking_server_info` reports the server `version` and source `commit` baked into the binary and compares the commit with the current project git HEAD: `server_stale: true` with a restart hint means the process predates source fixes and must be restarted with a fresh build (`go build .`). The same condition is logged as a warning to stderr at server startup. The commit comes from VCS build stamping for `go build` and from `-ldflags` injection in release builds, and is also appended to the MCP implementation version.

Resources:

- `tasking://project` — project metadata and validation information.
- `tasking://tree` — hierarchy with states and relations.
- `tasking://ready` — entities ready for work.
- `tasking://entities/{id}` — one entity with metadata, Markdown, state, and relations.

Tools:

- Read: `tasking_search`, `tasking_get`, `tasking_tree`, `tasking_ready`, `tasking_find_similar`, `tasking_find_parent_candidates`, `tasking_find_complex_tasks`, `tasking_plan_decomposition`, `tasking_related`, `tasking_analyze_priorities`, `tasking_validate`, `tasking_server_info`.
- Logic sources: `tasking_logic_list`, `tasking_logic_read`, `tasking_logic_diagnostics`, `tasking_logic_validate`, `tasking_logic_reload`.
- Write: `tasking_create`, `tasking_update`, `tasking_move`, `tasking_set_dependencies`, `tasking_link_related`, `tasking_unlink_related`, `tasking_adjust_priorities`, `tasking_decompose_task`, `tasking_complete`, `tasking_reopen`, `tasking_delete`, `tasking_restore`.
- Documents: `tasking_document_create`, `tasking_document_list`, `tasking_document_get`, `tasking_document_update`, `tasking_document_delete`.
- UX research: `tasking_ux_start`, `tasking_ux_action`, `tasking_ux_observe`, `tasking_ux_finish`, `tasking_ux_create_tasks`, `tasking_ux_replay`, `tasking_ux_compare`, `tasking_ux_save_baseline`.
- Work selection: `tasking_pick_work`.
- Regression: `tasking_regression_plan_create`, `tasking_regression_plan_list`, `tasking_regression_plan_get`, `tasking_regression_plan_update`, `tasking_regression_plan_delete`, `tasking_regression_plan_restore`, `tasking_regression_run_record`.

Document tools use typed inputs and outputs with `id`, `title`, `entity_id`, `content`, timestamps, and `deleted_at`; reads and mutations also include canonical Markdown. `tasking_document_list` requires `entity_id` and returns only active documents linked to that entity, sorted by creation time and ID. Update accepts optional `title` and `content`; delete preserves the file and sets `deleted_at`.

Logic source tools read the business-logic layers (built-in, personal, project) through the same application service as the TUI and CLI. Source editing stays outside these tools; reload is their only mutating operation.

- **`tasking_logic_list`:** With optional `layer` filter, returns every source file with its line count, every definition with its layer, file, line, and a `winner` flag marking the effective origin of the name, and the layer load issues.
- **`tasking_logic_read`:** Takes `layer` and `file` and returns the source content; unknown layers and missing files return structured errors.
- **`tasking_logic_diagnostics`:** With optional `layer` filter, returns the unified diagnostics journal — load errors with layer, file, and position, and runtime hook errors with the definition name and position.
- **`tasking_logic_validate`:** Takes `layer` and `file`, checks the source in an isolated interpreter with the configured limits, and returns `valid` plus an optional structured `issue`; it does not change the active engine or journal.
- **`tasking_logic_reload`:** Reloads all layers through the application service and returns the current diagnostics, loaded files and definitions, and hook sets before and after the reload.

A typical ACP workflow is `tasking_logic_read` → external editor change → `tasking_logic_validate` → `tasking_logic_reload` → `tasking_logic_diagnostics`; the test suite exercises this sequence and concurrent validate/reload calls through real stdio MCP clients.

`tasking_find_similar` ranks task, subtask, and bug candidates related by content or context to the source `id`, without network or LLM calls.

- **Filters:** Optional filters are `kinds`, `ancestor_id`, `min_score`, `limit`, `include_done`, and `include_deleted`. Defaults are task/subtask/bug, `min_score: 0`, `limit: 10`, and false for both inclusion flags.
- **Candidate fields:** Each candidate carries a [0,1] `score`, `already_related`, and explainable `reasons` with factor `name`, `weight`, factor `score`, matched `terms`, and `distinctive_terms`.
- **Ranking order:** Ranking is deterministic: descending score, smaller numeric priority, earlier creation, then ID.
- **Relation semantics:** `related_to` is a symmetric non-blocking relation, unlike the directional and completion-blocking `depends_on`. Adding a relation can change later related-neighbor scores, so candidate search should be rerun after linking.

```json
{
  "id": "TSK-01ARZ3NDEKTSV4RRFFQ69G5FAV",
  "min_score": 0.45,
  "limit": 3
}
```

An abridged response is:

```json
{
  "source": {"id": "TSK-01ARZ3NDEKTSV4RRFFQ69G5FAV"},
  "candidates": [
    {
      "entity": {"id": "BUG-01ARZ3NDEKTSV4RRFFQ69G5FAV"},
      "score": 0.62,
      "already_related": false,
      "reasons": [
        {"name": "title", "weight": 0.4, "score": 0.8, "terms": ["login"], "distinctive_terms": ["login"]}
      ]
    }
  ],
  "defaults": {"limit": 3, "min_score": 0.45, "kinds": ["task", "subtask", "bug"], "include_done": false, "include_deleted": false}
}
```

`tasking_related` lists the task, subtask, or bug entities related to the given ID regardless of which side stores the relation, each with the canonical pair IDs (`holder` is the lexicographically smaller ID, `other` the counterpart). Related entities keep their real state: a deleted counterpart is still listed as `deleted` instead of being hidden, and an entity without relations returns an empty list. Epics and stories cannot hold relations and return a structured error.

```json
{
  "id": "BUG-01ARZ3NDEKTSV4RRFFQ69G5FAV"
}
```

```json
{
  "source": {"id": "BUG-01ARZ3NDEKTSV4RRFFQ69G5FAV"},
  "relations": [
    {
      "entity": {"id": "TSK-01ARZ3NDEKTSV4RRFFQ69G5FAV", "state": "ready"},
      "pair": {"holder": "BUG-01ARZ3NDEKTSV4RRFFQ69G5FAV", "other": "TSK-01ARZ3NDEKTSV4RRFFQ69G5FAV"}
    }
  ]
}
```

`tasking_analyze_priorities` performs a read-only, deterministic priority analysis of a single entity (`id`), a branch (`ancestor_id` restricts the scope to descendants), or the whole project.

- **Observations:** Report hierarchy and dependency anomalies (missing parent, parent cycle, non-epic ancestor, missing or invalid dependency) with stable IDs and `critical`, `warning`, or `info` severity.
- **Recommendations:** Reuse the priority heuristics and carry stable IDs, current and suggested values, score, reasons, and numeric factors, sorted by score with deterministic tie-breakers. Smaller numeric priority means higher urgency, so recommendations decrease the number.
- **Defaults and errors:** The response echoes the applied defaults: all five kinds, `min_score: 0`, `limit: 10`, and false for `include_done` and `include_deleted`; unknown IDs and invalid filters return structured errors.

```json
{
  "ancestor_id": "EPI-01ARZ3NDEKTSV4RRFFQ69G5FAV",
  "kinds": ["task", "subtask", "bug"],
  "min_score": 0.3,
  "limit": 5
}
```

An abridged response is:

```json
{
  "scope": {"ancestor_id": "EPI-01ARZ3NDEKTSV4RRFFQ69G5FAV", "entities": 4},
  "algorithm_version": "priority-recommendations-v1",
  "observations": [],
  "recommendations": [
    {
      "id": "PR1:ready_order:TSK-01ARZ3NDEKTSV4RRFFQ69G5FAV",
      "algorithm_version": "priority-recommendations-v1",
      "rule": "ready_order",
      "entity": {"id": "TSK-01ARZ3NDEKTSV4RRFFQ69G5FAV"},
      "current_priority": 50,
      "suggested_priority": 10,
      "score": 0.28,
      "reasons": ["A ready task with lower impact should retain the later position."],
      "factors": [{"name": "priority_gap", "value": 0.4, "weight": 0.7, "contribution": 0.28}]
    }
  ],
  "defaults": {"limit": 5, "min_score": 0.3, "kinds": ["task", "subtask", "bug"], "include_done": false, "include_deleted": false}
}
```

`tasking_find_parent_candidates` ranks existing entities as parents for a new `task` or `bug` draft (`kind` and `title` required, optional `description`, `ancestor_id`, `min_score`, `limit`).

- **Matching scope:** Task drafts are matched against active stories and bug drafts against active tasks. Done and deleted entities are excluded, and epics or stories appear only as ancestor context in the full ancestor chain, never as a direct parent contrary to the hierarchy rules.
- **Scoring:** Reuses the local deterministic similarity service (Unicode/case/whitespace normalization, title and description with IDF weighting, kind compatibility, and branch closeness through ancestor titles) without LLM or network calls.
- **Results:** Each candidate carries the proposed `parent_id`, a full entity view, the ancestor chain, the score, and explainable reasons. Results are sorted by score with deterministic tie-breakers, the response echoes the applied defaults, and the tool never creates entities or changes parents.
- **Errors:** Unsupported kinds and empty titles return structured errors.

`tasking_find_complex_tasks` ranks open tasks by the local `complexity-v1` score for decomposition recommendations, with optional `ancestor_id`, `min_score`, `limit`, and `include_done` (false by default; deleted tasks are always excluded).

- **Candidate fields:** Every candidate reports the algorithm version, the score with weighted signals and text evidence, the text/context volume, existing active subtask and bug children with their states, unfinished dependencies, and readiness.
- **Suitability:** Each candidate also carries a `suitable` flag with machine-readable reasons (`no_complexity_signals`, `already_decomposed`, `blocked`, `done`) so an agent can pick a task that is actually worth and ready for decomposition.
- **Score meaning:** The score describes structural signals in the current description and context; it is not a calendar-time or person-hours estimate.
- **Ordering and defaults:** Results are sorted by score with deterministic tie-breakers and repeat calls on unchanged data reproduce the same list. The response echoes the applied defaults (`limit: 10`, `min_score: 0`, `include_done: false`), invalid filters return structured errors, and nothing is written.

```json
{
  "ancestor_id": "EPI-01ARZ3NDEKTSV4RRFFQ69G5FAV",
  "min_score": 0.2,
  "limit": 5
}
```

An abridged response is:

```json
{
  "algorithm_version": "complexity-v1",
  "candidates": [
    {
      "entity": {"id": "TSK-01ARZ3NDEKTSV4RRFFQ69G5FAV", "state": "ready"},
      "score": 0.7,
      "suitable": true,
      "suitability_reasons": [],
      "signals": [
        {
          "name": "independent_results",
          "value": 1,
          "weight": 0.2,
          "contribution": 0.2,
          "evidence": [{"field": "description", "text": "Update queue storage"}]
        }
      ],
      "context": {"text_runes": 120, "words": 20, "dependencies": 0, "related": 0, "children": 0},
      "children": [],
      "blocked_by": []
    }
  ],
  "defaults": {"limit": 5, "min_score": 0.2, "include_done": false}
}
```

`tasking_plan_decomposition` drafts ordered subtask plans for an active task, childless subtask, or bug from its own description (`id` required, optional `refinement`), without writing anything.

- **Extraction:** The local planner extracts independent results from Markdown list items and semicolon- or conjunction-separated outcomes. It keeps their original wording as draft titles and descriptions, inherits the source priority, and never invents requirements or dependencies; drafts carry stable indexes so later creation steps can wire dependencies explicitly.
- **Childless sources:** Decomposing a childless subtask plans sibling subtask drafts for its parent task, while decomposing a childless bug plans sibling fix-bug drafts for the same parent task (reported in the `draft_kind` field and warning, and in each `planned` item's `kind`). Both warn that the source is completed during apply: the subtask with a decomposition result, the bug with a resolution listing the fix bug IDs.
- **Output:** Includes a stable plan fingerprint, the source entity with its version, complexity signals, existing active children, and warnings (existing children, unclear acceptance, a single outcome, or nothing extractable).
- **Ambiguous prose:** Returns `needs_clarification` with a question instead of a plan, and the agent can retry with `refinement` containing the outcomes as newline- or semicolon-separated items.
- **Multi-line refinement:** In `refinement`, multiple non-empty newline-separated lines are treated as the explicit outcome list — each line becomes one draft and internal semicolons inside a line never split it.
- **Single-line refinement:** A single-line `refinement` is split on semicolons, but any segment after `;` that starts with a continuation conjunction/subordinator (`и`, `а`, `но`, `что`, `чтобы`, `and`, `but`, `so that`, etc.) is merged back into the preceding item.
- **Merged segments:** A segment after a semicolon is also merged back when it lacks a leading action verb (Russian infinitive/imperative or English base/`-ing` form) or a `Label:` prefix. It is appended to the preceding item as (`; ` + segment) rather than emitted as a fragment draft.
- **Titles and separators:** Draft titles are taken from the text before the first semicolon, so merged continuation details stay in the description and never pollute draft titles. `refinement` is split only on newlines and semicolons — the word `and` is never treated as a separator by itself, and a leading `and ` after a semicolon merely marks a continuation segment to merge.

Unknown IDs, kinds other than task, subtask, and bug, subtasks and bugs with active children, and done or deleted sources return structured errors.

```json
{
  "id": "TSK-01ARZ3NDEKTSV4RRFFQ69G5FAV",
  "refinement": "Update queue storage\nAdd the queue worker\nUpdate the queue documentation"
}
```

An abridged response is:

```json
{
  "algorithm_version": "decomposition-planner-v1",
  "source": {
    "id": "TSK-01ARZ3NDEKTSV4RRFFQ69G5FAV",
    "version": {"digest": "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef", "exists": true}
  },
  "fingerprint": "abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789",
  "drafts": [
    {"index": 0, "title": "Update queue storage", "description": "Update queue storage", "priority": 20, "depends_on_indexes": []},
    {"index": 1, "title": "Add the queue worker", "description": "Add the queue worker", "priority": 20, "depends_on_indexes": []},
    {"index": 2, "title": "Update the queue documentation", "description": "Update the queue documentation", "priority": 20, "depends_on_indexes": []}
  ],
  "signals": [],
  "existing_children": [],
  "warnings": [],
  "needs_clarification": false,
  "questions": []
}
```

`tasking_regression_plan_list` and `tasking_regression_plan_get` return deterministic regression plan views.

- **List input:** `entity_id` and `include_deleted` (deleted plans are hidden by default).
- **Get input:** `id` and optional `include_runs`.
- **View content:** Cases with IDs, steps, priorities, and enabled flags, the latest run with pass/fail/blocked/skipped/not_run counts and overall status, and the plan file version. Get additionally returns the canonical Markdown and, with `include_runs`, the full run history sorted by creation time and ID.

Plans keep their stored data regardless of the target entity state, an unknown parent filter returns an empty list, and unknown plan IDs return structured `not_found` errors.

List request and abridged response:

```json
{"entity_id": "TSK-01ARZ3NDEKTSV4RRFFQ69G5FAV", "include_deleted": false}
```

```json
{
  "entity_id": "TSK-01ARZ3NDEKTSV4RRFFQ69G5FAV",
  "include_deleted": false,
  "plans": [
    {
      "id": "RPL-01ARZ3NDEKTSV4RRFFQ69G5FAV",
      "entity_id": "TSK-01ARZ3NDEKTSV4RRFFQ69G5FAV",
      "title": "Login regression",
      "cases": [{"id": "RLC-01ARZ3NDEKTSV4RRFFQ69G5FAV", "title": "Valid login", "enabled": true}],
      "version": {"digest": "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef", "exists": true}
    }
  ]
}
```

Get request with history and its abridged response:

```json
{"id": "RPL-01ARZ3NDEKTSV4RRFFQ69G5FAV", "include_runs": true}
```

```json
{
  "plan": {"id": "RPL-01ARZ3NDEKTSV4RRFFQ69G5FAV", "title": "Login regression"},
  "markdown": "---\nschema: 1\n",
  "version": {"digest": "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef", "exists": true},
  "latest_run": {"id": "RRN-01ARZ3NDEKTSV4RRFFQ69G5FAV", "overall_status": "pass"},
  "runs": [{"id": "RRN-01ARZ3NDEKTSV4RRFFQ69G5FAV", "overall_status": "pass"}]
}
```

`tasking_regression_plan_create` creates a regression plan for an active task, subtask, or bug.

- **Inputs:** `entity_id` and `title` (required), plus optional `description` and `cases`. Each case accepts `title`, `preconditions`, `steps`, `expected`, `priority`, and `enabled`; cases default to priority 0 and enabled.
- **Response:** Returns the created plan ID, the full plan view with the file version, the canonical Markdown, and a computed case summary (`total`/`enabled`/`disabled`).
- **Rejections:** An unknown or deleted target, an unsupported target kind, an empty title, or an invalid case (enabled cases need a title, an expected result, and at least one non-empty step) rejects the whole call with structured errors and creates no plan file or index entry.

```json
{
  "entity_id": "TSK-01ARZ3NDEKTSV4RRFFQ69G5FAV",
  "title": "Login regression",
  "description": "Check the login flow",
  "cases": [
    {"title": "Valid login", "preconditions": "User exists", "steps": ["Open login", "Submit"], "expected": "Dashboard opens", "priority": 10}
  ]
}
```

An abridged create response is:

```json
{
  "plan": {"id": "RPL-01ARZ3NDEKTSV4RRFFQ69G5FAV", "title": "Login regression", "cases": [{"id": "RLC-01ARZ3NDEKTSV4RRFFQ69G5FAV", "title": "Valid login"}]},
  "markdown": "---\nschema: 1\n",
  "version": {"digest": "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef", "exists": true},
  "case_summary": {"total": 1, "enabled": 1, "disabled": 0}
}
```

`tasking_regression_plan_update` replaces plan metadata and the full ordered case list (`id`, optional `expected_version`, optional `title`, `description`, and `cases`; omitted fields stay unchanged, omitted `cases` keep the existing list).

- **Case IDs:** Cases passed with their existing IDs keep them across the update so run results stay addressable; cases without an ID receive fresh IDs.
- **Update outcomes:** A repeated identical update returns `changed=false` without writing, a stale `expected_version` returns `version_conflict`, and invalid cases reject the whole write; run history is never modified.

`tasking_regression_plan_delete` and `tasking_regression_plan_restore` soft-delete and restore plans with `id` and optional `expected_version`; repeats return `changed=false` and both keep the plan file and its run history intact.

Update request preserving the case ID and its abridged response:

```json
{
  "id": "RPL-01ARZ3NDEKTSV4RRFFQ69G5FAV",
  "expected_version": {"digest": "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef", "exists": true},
  "title": "Login regression v2",
  "cases": [
    {"id": "RLC-01ARZ3NDEKTSV4RRFFQ69G5FAV", "title": "Valid login", "steps": ["Open login", "Submit"], "expected": "Dashboard opens", "enabled": true}
  ]
}
```

```json
{
  "changed": true,
  "plan": {"id": "RPL-01ARZ3NDEKTSV4RRFFQ69G5FAV", "title": "Login regression v2"},
  "markdown": "---\nschema: 1\n",
  "version": {"digest": "abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789", "exists": true},
  "case_summary": {"total": 1, "enabled": 1, "disabled": 0}
}
```

Soft-delete and restore requests use the same version contract:

```json
{
  "id": "RPL-01ARZ3NDEKTSV4RRFFQ69G5FAV",
  "expected_version": {"digest": "abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789", "exists": true}
}
```

A delete response contains `changed: true`, a non-null `plan.deleted_at`, and the fresh `version`; a repeated delete returns `changed=false` without rewriting the file:

```json
{
  "changed": true,
  "plan": {"id": "RPL-01ARZ3NDEKTSV4RRFFQ69G5FAV", "deleted_at": "2026-12-25T12:00:00Z"},
  "version": {"digest": "fedcba9876543210fedcba9876543210fedcba9876543210fedcba9876543210", "exists": true}
}
```

Pass the current version to `tasking_regression_plan_restore` to clear `deleted_at` while preserving cases and history:

```json
{
  "changed": true,
  "plan": {"id": "RPL-01ARZ3NDEKTSV4RRFFQ69G5FAV", "deleted_at": null},
  "version": {"digest": "456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123", "exists": true}
}
```

`tasking_regression_run_record` appends a run to a plan.

- **Inputs:** `plan_id`, optional `expected_version` of the plan file, and optional `started_at`/`finished_at` defaulting to the current time.
- **Results input:** Per-case `results` with `case_id`, `status` (`pass`, `fail`, `blocked`, `skipped`, `not_run`), and `note`, plus an optional Markdown `summary`.
- **Validation rules:** Every enabled case must appear exactly once with a valid status. Disabled cases accept only `skipped` or `not_run` and default to `skipped`.
- **Response:** Returns the run ID, the plan digest it was recorded against, the full results, and computed pass/fail/blocked/skipped/not_run counts with the overall status.
- **Errors:** Unknown plans return `not_found`; a deleted plan, an unknown or duplicate case, a missing result for an enabled case, or an invalid status return structured errors; and a stale plan version returns `version_conflict`. Failed calls write no run.

```json
{
  "plan_id": "RPL-01ARZ3NDEKTSV4RRFFQ69G5FAV",
  "expected_version": {"digest": "abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789", "exists": true},
  "started_at": "2026-12-25T10:00:00Z",
  "finished_at": "2026-12-25T10:05:00Z",
  "results": [
    {"case_id": "RLC-01ARZ3NDEKTSV4RRFFQ69G5FAV", "status": "pass", "note": "Dashboard opened"}
  ],
  "summary": "Release check passed"
}
```

An abridged append-only run response is:

```json
{
  "run": {
    "id": "RRN-01ARZ3NDEKTSV4RRFFQ69G5FAV",
    "plan_id": "RPL-01ARZ3NDEKTSV4RRFFQ69G5FAV",
    "entity_id": "TSK-01ARZ3NDEKTSV4RRFFQ69G5FAV",
    "plan_digest": "abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789",
    "counts": {"pass": 1, "fail": 0, "blocked": 0, "skipped": 0, "not_run": 0},
    "overall_status": "pass",
    "summary": "Release check passed",
    "results": [{"case_id": "RLC-01ARZ3NDEKTSV4RRFFQ69G5FAV", "status": "pass", "note": "Dashboard opened"}],
    "started_at": "2026-12-25T10:00:00Z",
    "finished_at": "2026-12-25T10:05:00Z",
    "created_at": "2026-12-25T10:05:00Z"
  }
}
```

`tasking_link_related` connects two task, subtask, or bug entities as related (`id`, `related_id`, optional `expected_version` of the `id` entity) and returns `created`, the canonical pair (`holder` is the lexicographically smaller ID), and fresh views with versions of both sides.

- **Idempotency:** The call is idempotent in both directions: an existing pair, in either direction, returns `created=false` without writing anything.
- **Errors:** Self-links, epic or story sources or counterparts, deleted entities, unknown IDs, and stale versions return structured `invalid_argument`, `not_found`, or `version_conflict` errors without partial writes, and dependencies and parents are never modified.

```json
{
  "id": "TSK-01ARZ3NDEKTSV4RRFFQ69G5FAV",
  "related_id": "BUG-01ARZ3NDEKTSV4RRFFQ69G5FAV",
  "expected_version": {"digest": "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef", "exists": true}
}
```

```json
{
  "created": true,
  "pair": {"holder": "BUG-01ARZ3NDEKTSV4RRFFQ69G5FAV", "other": "TSK-01ARZ3NDEKTSV4RRFFQ69G5FAV"},
  "source": {"id": "TSK-01ARZ3NDEKTSV4RRFFQ69G5FAV"},
  "other": {"id": "BUG-01ARZ3NDEKTSV4RRFFQ69G5FAV"}
}
```

`tasking_unlink_related` removes the relation between two entities with the same inputs and returns `removed`, the canonical pair, the source view with its fresh version, and the current relation list of the source. Removing an absent pair is a safe no-op with `removed=false` in either direction, self-links are rejected with `invalid_argument`, and unknown IDs and stale versions return `not_found` and `version_conflict` without changing any Markdown; only the relation is removed, entities, dependencies, and parents stay untouched.

```json
{
  "id": "BUG-01ARZ3NDEKTSV4RRFFQ69G5FAV",
  "related_id": "TSK-01ARZ3NDEKTSV4RRFFQ69G5FAV"
}
```

```json
{
  "removed": true,
  "pair": {"holder": "BUG-01ARZ3NDEKTSV4RRFFQ69G5FAV", "other": "TSK-01ARZ3NDEKTSV4RRFFQ69G5FAV"},
  "source": {"id": "BUG-01ARZ3NDEKTSV4RRFFQ69G5FAV"},
  "relations": []
}
```

`tasking_adjust_priorities` previews or atomically applies a batch of priority changes from explicit `{id, priority, expected_version}` items or `recommendation_ids` from `tasking_analyze_priorities`.

- **Confirmation:** `dry_run` defaults to true and `dry_run: false` is the explicit confirmation that applies the batch.
- **Output:** Every entry reports per-entity before/after priority metrics, the entity view with its version, and the applied recommendation ID. The response separates preview, no-ops, and applied changes and carries the ranking impact across sibling, branch, ready-work, and pick-work orderings.
- **Atomicity and idempotency:** The batch is revalidated under the project lock, so any stale version or invalid item rejects the whole operation without partial writes, unknown or vanished recommendations return structured errors, and repeating the same apply is an idempotent no-op.

```json
{
  "changes": [
    {
      "id": "TSK-01ARZ3NDEKTSV4RRFFQ69G5FAV",
      "priority": 10,
      "expected_version": {"digest": "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef", "exists": true}
    }
  ],
  "dry_run": true
}
```

An abridged dry-run response is:

```json
{
  "dry_run": true,
  "preview": [
    {
      "entity": {"id": "TSK-01ARZ3NDEKTSV4RRFFQ69G5FAV"},
      "previous_priority": 50,
      "priority": 10,
      "before": {"priority": 50, "state": "ready"},
      "after": {"priority": 10, "state": "ready"},
      "no_op": false
    }
  ],
  "no_ops": [],
  "applied": []
}
```

Set `dry_run` to false with the same explicit changes or recommendation IDs to write the validated batch atomically; the response then places changed entries in `applied` instead of `preview`.

`tasking_decompose_task` applies a decomposition plan to an active task, childless subtask, or childless bug:

- **Active task:** Creates child subtasks.
- **Childless subtask:** Creates sibling subtasks under its parent task.
- **Childless bug:** Creates sibling **fix bugs** — `kind: bug` — under its parent task, preserving bug reporting semantics.
- **Source and plan inputs:** `id`, optional `expected_version` of the parent task (or of the source subtask or bug when decomposing it), `fingerprint` from `tasking_plan_decomposition`, and `dry_run` (true by default).
- **Refinement input:** Optional `refinement` with the same clarification text the plan was built from, so the fingerprint can be reproduced. Split on newlines first: multi-line refinements keep one draft per line even when lines contain `;`; single-line refinements split on `;` and merge continuation fragments into the previous item.
- **Draft and result overrides:** Explicit `subtasks` that the agent may edit, and optional `source_result` overriding the default result recorded on the decomposed source — `Decomposed` for a subtask, or `Decomposed into fix bugs: <ids>` listing all resulting fix bug IDs for a bug.

Plan application follows these rules:

- **Planned drafts:** An empty subtasks list with a matching fingerprint applies the planned drafts as-is.
- **Rejections:** A mismatching fingerprint reports the current plan fingerprint and reminds the caller to pass the same refinement. A stale parent or source version, duplicate draft titles, an ambiguous dedup marker, a decomposed subtask with unfinished dependencies, or an empty draft list rejects the whole operation.
- **Source vs. parent:** The output names the source entity being decomposed separately from the parent task that receives the drafts.
- **Preview:** Reports each draft's target `kind` (`subtask` or `bug`) and action `create`, `no_op` with an existing child ID and state when the plan was already applied, or `conflict` when a dedup marker matches several existing children. It also reports the dependency graph by batch index, the parent metrics, and the impact.
- **Impact on ranking:** The parent leaves the pick-work leaf ranking once it has active children and its projected state becomes `open`.
- **Atomic creation:** Applying creates the whole batch in one transaction under the project lock and validates non-empty unique titles.
- **Priorities:** Uses each draft's priority (explicit or inherited from the source) and applies `default_priority.subtask` or `default_priority.bug` according to the created kind when the service draft priority is omitted.
- **Dependencies and parent fields:** Resolves `depends_on` indexes into real created IDs with cycle detection and keeps the parent title, description, priority, and state untouched.
- **Idempotency marker:** Stamps each created item with the plan fingerprint marker so repeating the same plan reports the existing children as no-ops instead of creating duplicates.

Decomposing a subtask or bug completes the source with its decomposition result in the same transaction, so the parent task completes automatically when every remaining child is done; a done or deleted source and a subtask or bug with active children return structured errors.

The following explicitly applies an edited two-item plan; omit `dry_run` or set it to true to receive the same planned actions without writing:

```json
{
  "id": "TSK-01ARZ3NDEKTSV4RRFFQ69G5FAV",
  "expected_version": {"digest": "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef", "exists": true},
  "refinement": "Update queue storage\nAdd the queue worker",
  "fingerprint": "abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789",
  "subtasks": [
    {"title": "Update queue storage"},
    {"title": "Add the queue worker", "depends_on": [0]}
  ],
  "dry_run": false
}
```

An abridged apply response is:

```json
{
  "dry_run": false,
  "source": {"id": "TSK-01ARZ3NDEKTSV4RRFFQ69G5FAV"},
  "parent": {"id": "TSK-01ARZ3NDEKTSV4RRFFQ69G5FAV"},
  "fingerprint": "abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789",
  "planned": [
    {"index": 0, "title": "Update queue storage", "action": "create"},
    {"index": 1, "title": "Add the queue worker", "depends_on": [0], "action": "create"}
  ],
  "created": [
    {"id": "SUB-01ARZ3NDEKTSV4RRFFQ69G5FAV"},
    {"id": "SUB-01ARZ3NDEKTSV4RRFFQ69G5FAW"}
  ],
  "impact": {"parent_leaves_pick_work": true, "projected_children": 2, "projected_parent_state": "open"}
}
```

`tasking_create` supports the follow-up workflow for closed work: creating a `subtask` or `bug` in a completed `task` reopens that task together with its completed story and epic in the same write and returns them under `reopened` as fresh entity views with new versions, so the agent can continue without preliminary `tasking_reopen` calls. Creations under an open parent have no `reopened` field, hidden parents and every other creation under a completed parent return structured `invalid_parent`, and a repeated creation on the already reopened task reports nothing extra.

Every entity returned by MCP reads, resources, work selection, and mutations includes a `version` object with the SHA-256 `digest` and `exists` flag of its canonical Markdown file. To prevent a lost update, pass the version obtained from an earlier response back to `tasking_update`:

```json
{
  "id": "TSK-01J...",
  "title": "Updated safely",
  "expected_version": {"digest": "SHA-256 digest from tasking_get", "exists": true}
}
```

Concurrent updates and lock contention are handled without silent overwrites or indefinite blocking.

- **Version conflict:** If another process changes the file first, the update is rejected with structured `version_conflict` and does not overwrite the newer content. Read a fresh entity and use its new `version` before retrying.
- **Lock busy:** When another Tasking process holds the project lock longer than `lock.project_wait_seconds`, the tool returns structured `lock_busy` with a retry hint instead of blocking; retrying the same call later succeeds without any cleanup.
- **Fresh reads:** MCP entity and document reads reload storage from disk before responding, so a second process observes completed writes immediately without waiting for filesystem notifications.

`tasking_ux_start` loads a persona and scenario from `.tasking/ux`, starts one isolated SimulationScreen session, and returns its goal, success criteria, and first snapshot. Only one session can be active; it is cleaned up on timeout, cancellation, or MCP server shutdown without modifying the source project.

Each session pins its locale and deterministic base configuration:

- **Locale selection:** The session pins the interface locale so screens and criteria are reproducible regardless of the server locale. The optional `locale` input overrides the optional scenario `locale` field, and both default to `en-US`. The locale is recorded in the report and a replay reuses the locale of its source report.
- **Base configuration:** The base configuration of every UX session (start, replay, and TUI smoke runs) is always `config.Default()` with `nerdfont` pinned to `never` (text markers and rectangular borders, independent of `NERDFONT` or terminal fonts) and `locale` pinned to the session locale. Neither the server's live configuration nor host user/project XDG files leak into a session.
- **Configuration overrides:** Only scenario `fixture.configuration` user/project layers and explicit in-session settings changes override that base. A scenario needing a specific starting theme or Nerd Font icons must declare it in `fixture.configuration` or select it with actions.
- **Isolated epic groups:** Epic groups use a per-session store (`state.NewGroupStoreAt` inside the session's temporary root, attached via `Service.SetGroupStore`), so the operator's XDG groups, memberships, and lock are neither read nor modified and never appear as phantom group sections in the UX tree.
- **Epic group lifecycle:** Groups created inside a UX session live in that isolated store (and persist across `restart` actions) and are removed when the session closes, which also cleans up any session-state file written for the temporary project.

Criteria declare observable expectations over the final or any transient step snapshot:

- **Expectation fields:** Contained text in a control value or label (`control_id` plus `expected`) or in the page text (`expected`), the page name (`page`), the focused control (`focus`), cursor visibility (`cursor_visible`), the application state (`state_selected`, `state_dirty`, `state_busy`, `state_min_entities`), and the status line (`status_level` info or error, `status_contains`).
- **Evaluation and validation:** A criterion is achieved when every declared expectation holds on the same snapshot. Criteria without any observable expectation, with blank matcher values, or with an unknown status level are rejected by scenario validation.

This repository provides versioned personas and scenarios whose service-backed fixtures and success criteria are tested at 120×40 and 80×24.

- **Fixture contents:** Fixtures support entity timestamps, linked documents, custom themes, user/project configuration layers, and in-process test agents that use the real entity-context builder without launching external processes.
- **Permissions:** Their permission fixtures use the production `SecureHandler` for explicit read/write/terminal decisions and project-root validation.

`tasking_ux_action` requires an expectation and exactly one `key`, `text`, `click`, `resize`, `storage_write`, or `restart` action.

- **Restart:** Restart saves and reloads the isolated project's XDG session state, restoring selection, branches, and panel proportions without writing into the repository.
- **Storage write:** A storage write accepts one Markdown path directly under `.tasking/entities` or `.tasking/documents`, writes atomically, reloads the isolated service, and supports controlled corruption, recovery, and external updates without changing the source project.
- **Rebinding targets:** When a recorded `storage_write` is replayed on a fresh session with newly materialized ULIDs, its target is rebound before writing. A stale entity ID and filename are mapped to the current fixture entity matched uniquely by `(kind, title)` (ambiguous matches fall back to the recorded action unchanged), and stale `parent` is replaced with the current entity's parent.
- **Rebinding relations and documents:** Stale IDs in `depends_on`/`related_to` are mapped onto the current entity's dependency/relation targets, while IDs that already exist in the current session are kept (excess unmappable stale IDs are dropped). Fixture documents are matched by `(title, fixture entity)` and have both `id` and `entity_id` rebound.
- **Verbatim writes:** Local interactive writes whose IDs already exist in the current session (and writes that fail entity/document parsing) are written verbatim to their original path.
- **Step results:** Every action returns the step number, snapshot, state changes, and step-limit status.
- **Clicks:** A `click` accepts `control_id` or `x`/`y` coordinates, and a control click resolves the control's current position in the live layout. A recorded step keeps both the control id and the coordinates, so replays bind to the current layout and fall back to the recorded coordinates when the control no longer resolves.
- **Idle timeout:** `tasking_ux_start` accepts an optional `idle_timeout_seconds` and returns the effective value under the same name; zero selects the 300-second default. Every action and observation resets the inactivity timer.
- **After timeout:** After an idle timeout, `tasking_ux_action` and `tasking_ux_observe` return structured `session_finished` errors with `end_reason`, the deterministic `report_id`, and an action directing the agent to `tasking_ux_finish`. Finishing the same session saves and returns that report without accepting a late observation.

An active session keeps the persona, scenario, skill, and baseline definitions it was started with for its whole lifetime: editing those files while a session runs neither affects the session nor invokes actions in it, and new start or replay calls use the saved versions.

`tasking_ux_observe` records category, severity, expected, actual, impact, optional control and suggestion, with the current screen and action log attached as evidence.

`tasking_ux_finish` accepts a summary and a `goal_achieved` claim, evaluates scenario criteria and deterministic rules, and packs the report into the deterministic ZIP archive under the Tasking XDG state directory.

- **Computed goal status:** The stored report and the response `goal_achieved` are always computed from the evaluated criteria (non-empty and all achieved), using the exact formula `tasking_ux_replay` uses, so an interactive finish and its replay of the same route report the same `goal_achieved`.
- **Mismatched claim:** The input `goal_achieved` never overrides that computed value: when the claim differs from the evaluated result (for example `goal_achieved: true` with failed criteria), the session still finishes and saves the report, and the response sets `warning` describing the mismatch and failed-criteria count.
- **Response fields:** The response includes the report ID, paths, findings, counters, `goal_achieved`, and end reason. `paths.archive` is the filesystem path of the ZIP archive, and `paths.report_json`, `paths.report_markdown`, and `paths.steps_jsonl` are entry names inside it.
- **Repeat finish:** Repeating finish returns the same report without duplicating artifacts or restarting the driver.
- **Fingerprints:** Agent and deterministic-rule findings receive stable fingerprints based on normalized problem content, scenario, screen, and control, excluding report IDs, timestamps, and evidence paths.

`tasking_ux_create_tasks` turns report findings into Markdown bug drafts. It accepts `report_id`, `parent_id`, `min_severity`, optional `priority`, and `dry_run` (true by default).

- **Response grouping:** The response separates planned, duplicates, created, skipped, and conflicts. Creating a bug in a completed parent task reopens the task with its completed story and epic, and the response lists those views under `reopened`.
- **Priority and duplicates:** Actual creation goes through the domain service and uses `default_priority.bug` unless overridden. Repeating the operation does not create duplicates; completed or deleted duplicates require explicit reopen or restore.
- **Dry runs and errors:** Dry runs do not change storage, and per-entity creation errors are reported without deleting the report.

Review the draft first:

```json
{"report_id":"RPT-...","parent_id":"TSK-...","min_severity":"medium","dry_run":true}
```

Repeat with `"dry_run":false` only after confirming the planned bugs and selected parent.

`tasking_ux_replay` loads a saved report and repeats its key/text/click/resize/storage_write/restart actions in a new isolated session with the recorded terminal size and the locale recorded in the source report.

- **Rebound writes:** Replayed `storage_write` actions are rebound to the fresh session's entity and document IDs and parent references, so they update the intended fixture files rather than writing orphan files under the recording session's ULIDs.
- **Embedded report lookup:** If the XDG run is absent, `report_id` can reference the embedded report by its source report ID or the baseline's stable name, so versioned baselines remain replayable after state cleanup or transfer.
- **Validation and output:** It validates scenario, fixture, and rules versions, compares success criteria with the baseline, and saves a new report containing `replay_of_report_id`.
- **Synchronous call:** The call is synchronous: when it returns, the replay has fully finished and the response carries the final `end_reason`, `goal_achieved`, criteria comparison, and the new `report_id` — no separate completion notification exists, and progress is logged to the MCP server stderr.

Invalid or unknown actions stop replay without changing the source project or baseline report.

`tasking_ux_compare` accepts baseline and current report IDs and returns fixed, new, regressed, and unchanged findings in deterministic fingerprint order. A finding that reappears after disappearing is regressed when it is present in the replay history. The comparison includes goal status, action, return, deadlock, and deterministic-rule counts with deltas, plus explicit scenario/rules incompatibilities. It intentionally provides no aggregate UX score.

`tasking_ux_save_baseline` saves a selected report under a stable name in `.tasking/ux/baselines` as deterministic JSON and Markdown using atomic writes.

- **Retained data:** Baselines retain source and version metadata, findings, criteria, and metrics for later comparison after XDG state cleanup.
- **Snapshots:** Per-step post-action snapshots and the final snapshot are omitted unless `copy_snapshots` is explicitly true. The initial snapshot (the recorded terminal size) and every step's pre-action snapshot (coordinate-click rebinding) are always kept, so a default baseline stays replayable by name or source report ID.
- **Unchanged baseline:** Saving an unchanged baseline leaves its files byte-identical and creates no commit.
- **Auto-commit:** With auto-commit enabled, both baseline artifacts and any embedded snapshots are committed together to the selected user project; UX session fixtures and XDG run artifacts remain excluded.

Baseline sources are validated in the shared application service (`SaveUXBaseline`, `CreateUXBaseline`, `UpdateUXBaseline`, and `PreviewUXBaselineUpdate`), so MCP, TUI, and CLI follow the same rules:

- **Policy:** The report must have ended with `end_reason: finished`, `goal_achieved: true`, and every recorded success criterion achieved.
- **Rejection details:** Reports that fail this policy are rejected with a structured `invalid_argument` error whose `message` lists the failed criteria, `report_id` identifies the source, and `action` explains the next step. An existing baseline is never modified by a rejected update.
- **Replay reports:** Reports produced by replay (`replay_of_report_id` set) are rejected by default to prevent chains of replay-of-replay reports from accumulating rebound click coordinates and overwriting good baselines. Pass `allow_replay_report: true` only when you explicitly accept that replay as the baseline source.
- **Stale server:** Recording from a binary whose commit differs from the project HEAD requires `allow_stale_server: true`.

For `subtask` and `bug`, `tasking_complete` requires a non-whitespace `result`, either already stored or supplied in the same call. Other kinds retain their existing completion rules.

- **Updating the result:** A supplied result fills an empty stored result, while an existing non-empty result is preserved; use `tasking_update` to replace it explicitly.
- **Missing result:** A missing or blank result returns a structured `invalid_argument` error with `entity_id` and `field: "result"`; neither `completed_at` nor the stored file changes.
- **Re-completion and reopen:** The check also applies when completing an entity again after `tasking_reopen`. Reopen responses, entity resources, and canonical Markdown include the preserved `reopened_at` timestamp; automatic ancestor reopening is included in the same service operation and Git ChangeSet.

```json
{"id": "BUG-01ARZ3NDEKTSV4RRFFQ69G5FAT", "result": "Fixed the cause and verified it with protocol tests."}
```

`tasking_search` accepts optional `created`, `updated`, and `completed` objects with inclusive `from` and `to` RFC3339 timestamps. For example, `"created": {"from": "2026-12-01T00:00:00Z", "to": "2026-12-31T23:59:59Z"}` selects entities created in December. Entities without `completed_at` do not match a completion-date filter.

Every `tasking_search` response also includes a `counts` object: `total` is the number of matches before `limit` truncation, and `states` and `kinds` counter maps aggregate the same match set. Aggregated questions, such as how many open tasks exist, are therefore answerable from a limited response without fetching full entities.

`tasking_search` accepts a `has_children` boolean filter over active (not deleted) children: `true` keeps only parents, `false` keeps leaf entities without active children. Deleted children never count, so for kinds that cannot have dependencies a leaf entity is exactly one that can become `ready`. Asking how many stories have no tasks is therefore a single call: `"kinds": ["story"], "has_children": false`.

`tasking_pick_work` selects a ready task without active children, subtask, or bug. It accepts optional `ancestor_id`, `kinds`, `limit`, and `exclude_ids` filters. Candidates are ranked deterministically by priority, number of transitively unblocked entities, number of directly unblocked entities, creation time, and ID. The response includes the selected entity, alternatives, ranking reasons, and blocked candidates with their blocking dependencies. The operation only recommends work; it does not mutate storage.

