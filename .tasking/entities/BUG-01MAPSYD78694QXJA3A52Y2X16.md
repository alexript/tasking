---
schema: 1
id: BUG-01MAPSYD78694QXJA3A52Y2X16
kind: bug
title: 'UX dependencies-edit: Characters typed into the focused Fuzzy filter input are inserted literally; single-letter shortcuts (a/r) only act when the input is not focused'
priority: 30
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
created_at: 2026-12-25T14:33:41.864535308Z
updated_at: 2026-12-25T14:34:27.021274416Z
completed_at: null
reopened_at: null
deleted_at: null
---

## User scenario

dependencies-edit

## Steps to reproduce

Review the linked snapshots and action log for the observed sequence.

## Expected

Characters typed into the focused Fuzzy filter input are inserted literally; single-letter shortcuts (a/r) only act when the input is not focused

## Actual

Typing the text 'Shortcut candidate' into the focused Fuzzy input produced 'Shotcut cndidte': the letters 'r' and both 'a's were intercepted as the editor's remove/add shortcuts — Depends on changed from {Existing dependency, Removable dependency, Enter candidate} to {Shortcut candidate, Removable dependency, Enter candidate}, i.e. Existing dependency was removed and Shortcut candidate added without any explicit add/remove intent

## Impact

Filtering by a title containing 'a' or 'r' corrupts dependencies: unrelated relations are removed and candidates added while the user is only typing; data loss is silent (no error or confirmation)

## Suggestion

Route keystrokes to the focused input field first; only treat a/r as shortcuts when the filter input is empty or unfocused, and confirm removals

## Evidence

- Report: `RPT-01MAPR52Y522BYC026VVDT25D2`
- Control: `entity-form.parent`
- `action-log`: `steps.jsonl`
- `screen-step-000027-after`: `screens/step-000027-after.json`

<!-- tasking-ux:fingerprint=16652a2456d2fd9369edf230f63ffb06319f07f69968b070d796951fb1e73c2f -->
