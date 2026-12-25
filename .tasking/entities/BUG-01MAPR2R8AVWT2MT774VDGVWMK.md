---
schema: 1
id: BUG-01MAPR2R8AVWT2MT774VDGVWMK
kind: bug
title: 'UX move-entity: The parent dropdown for a task move lists only valid parents; completed stories are excluded or shown disabled'
priority: 10
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
created_at: 2026-12-25T14:01:07.082538311Z
updated_at: 2026-12-25T14:01:07.082538311Z
completed_at: null
reopened_at: null
deleted_at: null
---

## User scenario

move-entity

## Steps to reproduce

Review the linked snapshots and action log for the observed sequence.

## Expected

The parent dropdown for a task move lists only valid parents; completed stories are excluded or shown disabled

## Actual

The dropdown lists the completed "Done story" (STO-01MAPQ0V4DVC4CR3ZW25MA7QGZ) as a normal selectable option; selecting it fills the Parent field, and only pressing Save reveals "Error: ... invalid parent: ... is complete"

## Impact

The user can pick an invalid parent and only learns of the problem after attempting to save; error-driven correction loop instead of prevention

## Suggestion

Filter completed (and deleted) parents out of the move-form dropdown, or mark them disabled with a reason

## Evidence

- Report: `RPT-01MAPQ0V58RCARF74BXQH7PGY7`
- Control: `entity-form.parent`
- `action-log`: `steps.jsonl`
- `screen-step-000015-after`: `screens/step-000015-after.json`

<!-- tasking-ux:fingerprint=dbc296623ebc116e0e26687d7b3d8221fb394dd1d478559090d7ab825b649092 -->
