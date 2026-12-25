---
schema: 1
id: BUG-01MAPR2RH72PK3YD8YW2S3C995
kind: bug
title: 'UX move-entity: Visible dropdown indicator'
priority: 10
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: 'Коммит e3a50b3. Ложное срабатывание правила selector_without_affordance (rules v1): правило искало только «▼» в label/value контрола, а индикатор (▼ или nerd-font chevron U+F0043) рисуется dropDownView.Draw на экране и не входит в захваченное значение контрола. Правило (internal/ux/rules.go) теперь проверяет отрисованную строку контрола по bounds и принимает оба глифа; значение/label с индикатором тоже засчитывается. Тест TestRuleEngineSelectorAffordanceGlyphs: plain ▼, nerd-font chevron, индикатор в value, отсутствие индикатора, bounds вне текста. Проверка на архивном доказательстве (screens/step-000006-after отчёта RPT-01MAPQ0V58RCARF74BXQH7PGY7): находок нет. Baseline move-entity пересохранён из replay исправленным кодом (RPT-01MAQ6209FJ8NME7Y3AM52VBQD): 0 находок, критерии совпали. Проверки: gofmt, go test ./internal/ux ./internal/tui ./internal/mcpserver (зелёный), go vet ./..., go build. Часть про selector_without_affordance родительского бага BUG-01MAPJ99F1Y91XABQ8Q3SFFNES этим же коммитом закрыта; часть input_without_label (settings.keys) остаётся открытой.'
created_at: 2026-12-25T14:01:07.367353629Z
updated_at: 2026-12-25T18:11:43.974528514Z
completed_at: 2026-12-25T18:11:43.974528514Z
reopened_at: null
deleted_at: null
---

## User scenario

move-entity

## Steps to reproduce

Review the linked snapshots and action log for the observed sequence.

## Expected

Visible dropdown indicator

## Actual

Selector has no dropdown indicator

## Impact

The control does not expose its interactive affordance

## Evidence

- Report: `RPT-01MAPQ0V58RCARF74BXQH7PGY7`
- Control: `entity-form.parent`
- `action-log`: `steps.jsonl`
- `screen-step-000006-after`: `screens/step-000006-after.json`
- `screen-step-000006-before`: `screens/step-000006-before.json`

<!-- tasking-ux:fingerprint=8e0f62b80f6ab143659233b8355b77b75d42974739b3bc0cbcc3c2eed7c89a88 -->
