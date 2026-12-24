---
schema: 1
id: BUG-01MAM77KABWDY7GW2QN78N0AX0
kind: bug
title: 'UX create-first-task: arrow selection in open kind list is unobservable'
priority: 20
parent: TSK-01MA4Q6WNYJ8C1CSJK19GBM1VK
created_at: 2026-12-24T14:28:11.211644355Z
updated_at: 2026-12-24T14:28:11.211644355Z
completed_at: null
reopened_at: null
deleted_at: null
---

## User scenario

create-first-task

## Steps to reproduce

Review the linked snapshots and action log for the observed sequence (session 120x40, newcomer): open the create form on a selected task, focus the Kind selector, press Down (list opens), press Down again, press Enter.

## Expected

With the kind option list open, arrow navigation visibly moves the highlight one option at a time and Enter confirms the highlighted option, so a keyboard user can predict which kind will be chosen.

## Actual

After the first Down opened the options list (epic, story, task, subtask, bug), the second Down produced no observable state change, and Enter selected the first option (epic) instead of the previously selected subtask, resetting Parent to (none). The pointed option is not identifiable from the snapshot, so the outcome of arrow navigation plus Enter looked unpredictable. Recovery required extra steps (type-ahead b plus Enter).

## Impact

A keyboard-driven user cannot reliably confirm the intended kind via arrow keys while the list is open; an unintended kind (epic) got selected and the parent was silently reset.

## Suggestion

Make the highlighted option unambiguous during arrow navigation in the open dropdown list (visible marker plus a snapshot-identifiable cue), so Enter confirms the option the user navigated to.

## Evidence

- Report: `RPT-01MAM4RT0A8SWWVKHE3KVQ81PF` (steps 44-47, finding FND-000001, baseline create-first-task v3)
- Control: `entity-form.kind`
- `action-log`: `steps.jsonl`
- `screen-step-000055-after`: `screens/step-000055-after.json`

<!-- tasking-ux:fingerprint=701e282c22467f49cb37b61773e2882dded1a520f90979cf32a791d2debc53f4 -->
