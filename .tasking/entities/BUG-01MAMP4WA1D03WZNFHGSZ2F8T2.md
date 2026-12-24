---
schema: 1
id: BUG-01MAMP4WA1D03WZNFHGSZ2F8T2
kind: bug
title: TUI cannot set required subtask and bug result
priority: 20
parent: TSK-01MA4Q6WV05J5FVJ9JTNFKV5YC
created_at: 2026-12-24T18:48:50.7537257Z
updated_at: 2026-12-24T18:48:50.7537257Z
completed_at: null
reopened_at: null
deleted_at: null
---

## User scenario

complete-reopen-hierarchy

## Steps to reproduce

1. Select a ready subtask or bug whose result is empty.
2. Press `x`.
3. Observe the visible domain error `result must contain non-whitespace text`.
4. Press Enter to edit the entity and inspect the available fields.

## Expected

The edit form provides a way to enter and save a non-whitespace result so the next `x` can complete the subtask or bug.

## Actual

The TUI edit form contains only Title, Description, and Priority. Completion calls `CompleteWithVersion` directly, and no TUI path updates `Entity.Result`. The user remains in the same ready state and cannot satisfy the required-result rule through the UI.

## Impact

The requested complete/reopen UX scenario cannot complete a subtask or bug after the required-result error; everyday keyboard workflows are blocked for entities with an empty result.

## Suggested fix

Expose Result in the edit form for subtasks and bugs, persist it through the shared service, and cover the error → edit result → complete path with a real event-loop regression test.
