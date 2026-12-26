---
schema: 1
id: BUG-01MASKW380B0RGTQHN8FJCZ9N3
kind: bug
title: 'UX trash-restore: trash list has no keyboard focus — Down/r/Enter do nothing, restore works only by mouse'
priority: 10
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
created_at: 2026-12-26T16:45:17.952290057Z
updated_at: 2026-12-26T16:45:17.952290057Z
completed_at: null
reopened_at: null
deleted_at: null
---

## User scenario

trash-restore (session UXS-01MASKFHEJ45EBVCDPE84VR2K2, report RPT-01MASKFHEJ45EBVCDPE84VR2K2, finding FND-000001, severity high)

## Steps to reproduce

1. Open the trash screen with `t` (fixture: Deleted parent + Independent child deleted).
2. Press Down (twice), then `r`, then Enter.

## Expected

Per the trash footer («Enter/r restore»), Up/Down move the selection between trash records and Enter/r restore the selected record.

## Actual

Down twice, r, and Enter each produced no state change: the selected record never moved, the record was not restored, no control held focus (focus_control_id absent on every trash snapshot) and no selection highlight is rendered. Only a mouse click restores a record (verified: click restored Deleted parent, then Independent child). Esc closes the screen normally.

## Impact

Keyboard-only users cannot navigate the trash list or restore records with the advertised keys; restoration works only by mouse. The trash screen gives no visible indication of which record is selected.

## Suggestion

Give the trash list keyboard focus when the screen opens (SetFocus) and render a selection highlight, the same way the documents list and main tree do.

## Evidence

- Report: `RPT-01MASKFHEJ45EBVCDPE84VR2K2`
- Finding: `FND-000001` (fingerprint 23f255f620ef9e33a2b3e2f67c70d1e4e9f1f611c6b8c9f56a0c8777cf40f088)
- Steps 2–6 of the action log; snapshot screen-step-000007-after
