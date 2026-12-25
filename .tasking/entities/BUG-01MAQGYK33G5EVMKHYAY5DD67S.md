---
schema: 1
id: BUG-01MAQGYK33G5EVMKHYAY5DD67S
kind: bug
title: 'UX dependencies-validation: Dependency validation errors name the entities by their titles so the user can understand which relation was rejected'
priority: 10
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
created_at: 2026-12-25T21:15:45.123839415Z
updated_at: 2026-12-25T21:15:45.123839415Z
completed_at: null
reopened_at: null
deleted_at: null
---

## User scenario

dependencies-validation

## Steps to reproduce

Review the linked snapshots and action log for the observed sequence.

## Expected

Dependency validation errors name the entities by their titles so the user can understand which relation was rejected

## Actual

The status line shows machine IDs: Error: TSK-01MAQGAVQ7H91EAPH5F8S4M0P3: dependency cycle: TSK-01MAQGAVQ7H91EAPH5F8S4M0P3 depends on itself (and similar ID-only messages for direct/transitive cycle rejections)

## Impact

Users cannot map raw IDs to entity titles shown in the tree; they must guess which relation caused the error

## Suggestion

Render entity titles (with kind) in dependency error messages, e.g. Error: dependency cycle: Work task depends on itself

## Evidence

- Report: `RPT-01MAQGAVR9K9H0827J7RMQ8JTY`
- `action-log`: `steps.jsonl`
- `screen-step-000059-after`: `screens/step-000059-after.json`

<!-- tasking-ux:fingerprint=148c588fd211d50bdf250772e06c6593c74fc88340b086fefcd6742977f19c32 -->
