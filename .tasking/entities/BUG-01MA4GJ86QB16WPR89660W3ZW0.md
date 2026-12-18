---
schema: 1
id: BUG-01MA4GJ86QB16WPR89660W3ZW0
kind: bug
title: 'UX create-first-task: Visible dropdown indicator'
priority: 20
parent: TSK-01MA260392BVWJJ5NKW86CBS8F
result: |-
    ## Исправление

    `entity-form.parent` теперь отображает индикатор `▼`.

    ## Regression test

    Regression-тест фиксирует наличие индикатора Parent в UX snapshot.

    ## Проверка

    `tasking_ux_compare` для `RPT-01MA4GXJSF6K0CJZZEY3RZXS5K` вернул `selector_without_affordance-623b1395579a` в `fixed`; `new=[]`, `regressed=[]`.
created_at: 2026-12-18T12:03:26.551201592Z
updated_at: 2026-12-18T12:17:46.288014435Z
completed_at: 2026-12-18T12:17:46.288014435Z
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
- Control: `entity-form.parent`
- `action-log`: `steps.jsonl`
- `screen-step-000001-after`: `screens/step-000001-after.json`
- `screen-step-000001-before`: `screens/step-000001-before.json`

<!-- tasking-ux:fingerprint=623b1395579a8e6d74a2fb6cf0ba9510e13cdf83d28ee23de904e9eaf16499cf -->
