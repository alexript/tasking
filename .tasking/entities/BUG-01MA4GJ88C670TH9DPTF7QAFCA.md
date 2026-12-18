---
schema: 1
id: BUG-01MA4GJ88C670TH9DPTF7QAFCA
kind: bug
title: 'UX create-first-task: Visible dropdown indicator'
priority: 20
parent: TSK-01MA260392BVWJJ5NKW86CBS8F
result: |-
    ## Исправление

    `entity-form.kind` теперь отображает индикатор `▼`.

    ## Regression test

    Regression-тест фиксирует наличие индикатора Kind в UX snapshot.

    ## Проверка

    `tasking_ux_compare` для `RPT-01MA4GXJSF6K0CJZZEY3RZXS5K` вернул `selector_without_affordance-e08dcfcb08a4` в `fixed`; `new=[]`, `regressed=[]`.
created_at: 2026-12-18T12:03:26.604095064Z
updated_at: 2026-12-18T12:18:32.428611879Z
completed_at: 2026-12-18T12:18:32.428611879Z
deleted_at: null
---

## User scenario

create-first-task

## Steps to reproduce

Review the linked snapshots and action log for the observed sequence.

## Expected

Visible dropdown indicator

## Actual

Selector has no dropdown indicator

## Impact

The control does not expose its interactive affordance

## Evidence

- Report: `RPT-01MA4B9262J35SMJTMK5DHSZPS`
- Control: `entity-form.kind`
- `action-log`: `steps.jsonl`
- `screen-step-000001-after`: `screens/step-000001-after.json`
- `screen-step-000001-before`: `screens/step-000001-before.json`

<!-- tasking-ux:fingerprint=e08dcfcb08a422040aa5ed2f6d6be6873c60a2abad5bdbd802bb815caa61573f -->
