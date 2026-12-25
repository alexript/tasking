---
schema: 1
id: BUG-01MAQGYKBADC5WYJPXE53RQ0EY
kind: bug
title: 'UX dependencies-validation: The remove shortcut acts on the row the user is looking at, or is disabled when the Candidates panel is focused'
priority: 10
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
created_at: 2026-12-25T21:15:45.386888615Z
updated_at: 2026-12-25T21:15:45.386888615Z
completed_at: null
reopened_at: null
deleted_at: null
---

## User scenario

dependencies-validation

## Steps to reproduce

Review the linked snapshots and action log for the observed sequence.

## Expected

The remove shortcut acts on the row the user is looking at, or is disabled when the Candidates panel is focused

## Actual

With the Candidates panel focused and Work task highlighted as a candidate, pressing r removed Existing dependency from Current dependencies instead of acting on the visible candidate selection

## Impact

A relation the user is not looking at is silently removed; the visible candidate selection misleads about what r will do

## Suggestion

Scope r to the focused panel, or remove the currently highlighted candidate when the Candidates panel is focused

## Evidence

- Report: `RPT-01MAQGAVR9K9H0827J7RMQ8JTY`
- `action-log`: `steps.jsonl`
- `screen-step-000059-after`: `screens/step-000059-after.json`

<!-- tasking-ux:fingerprint=45234a9c2e15ef67101a4d9c471c792b9f311313c76315df4483952a88a1f842 -->
