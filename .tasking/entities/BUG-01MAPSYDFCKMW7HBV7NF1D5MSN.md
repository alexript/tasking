---
schema: 1
id: BUG-01MAPSYDFCKMW7HBV7NF1D5MSN
kind: bug
title: 'UX dependencies-edit: Clicking a row in the Current dependencies list selects/removes exactly the clicked entity'
priority: 30
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
created_at: 2026-12-25T14:33:42.12402529Z
updated_at: 2026-12-25T14:34:27.839152772Z
completed_at: null
reopened_at: null
deleted_at: null
---

## User scenario

dependencies-edit

## Steps to reproduce

Review the linked snapshots and action log for the observed sequence.

## Expected

Clicking a row in the Current dependencies list selects/removes exactly the clicked entity

## Actual

Clicking the 'Removable dependency' row (y=7) in the Current dependencies panel removed 'Shortcut candidate' (the first row) instead: Depends on changed from 4 items {Shortcut, Existing, Removable, Enter} to 3 items {Existing, Removable, Enter}, while the clicked row remained

## Impact

Dependency removal via mouse targets the wrong relation; users silently lose an unrelated dependency and keep the intended one

## Suggestion

Map click coordinates to the exact row under the cursor before activating remove; add a confirmation for removals

## Evidence

- Report: `RPT-01MAPR52Y522BYC026VVDT25D2`
- `action-log`: `steps.jsonl`
- `screen-step-000044-after`: `screens/step-000044-after.json`

<!-- tasking-ux:fingerprint=db90eb9e14a7dd3698351bd1a75da3120c385393f9b88ae8ba7ad9ffc4480e63 -->
