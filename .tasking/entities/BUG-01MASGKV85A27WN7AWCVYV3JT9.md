---
schema: 1
id: BUG-01MASGKV85A27WN7AWCVYV3JT9
kind: bug
title: 'UX documents-markdown-view: The document markdown wraps at the actual view width (about 116 columns at 120x40, about 76 at 80x24); the table renders with full cell text "Verify code rendering"'
priority: 10
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: 'Исправлено в c3a0fe4. Причина: preview и viewer документа рендерили markdown один раз при первой отрисовке, когда GetInnerRect давал ширину свежего примитива (~13 колонок), и никогда не перерендеривались после layout/resize. Оба обёрнуты в detailsPanel с onResize (паттерн regression_plan_form.showPreview): preview хранит индекс выбранного документа и перерендеривает его при смене ширины, viewer — содержимое открытого документа. Добавлен регрессионный тест TestDocumentsMarkdownWrapsAtPaneWidth (перенос на ширине панели 120x40 и 80x24, таблица с полным текстом ячейки). Проверки: gofmt, go test ./..., go test -race ./..., go vet ./..., go build . — все зелёные.'
created_at: 2026-12-26T15:48:21.893538815Z
updated_at: 2026-12-26T16:11:10.939083146Z
completed_at: 2026-12-26T16:11:10.939083146Z
reopened_at: null
deleted_at: null
---

## User scenario

documents-markdown-view

## Steps to reproduce

Review the linked snapshots and action log for the observed sequence.

## Expected

The document markdown wraps at the actual view width (about 116 columns at 120x40, about 76 at 80x24); the table renders with full cell text "Verify code rendering"

## Actual

The document view opened at 120x40 renders the markdown hard-wrapped at ~15-20 columns: one word per line ("Structure and / navigation"), the two-column table shredded into truncated fragments ("Se… │ Pu…", "Ver/ify cod/e ren/der/ing"), so the cell text "Verify code rendering" is not readable anywhere. After resize to 80x24 the wrapping stays identical (steps 4 and 7): the document never re-renders at the actual view width.

## Impact

Linked documents are effectively unreadable in the document view and the documents preview: every word wraps onto its own line, tables lose their content, and reading a long document requires scrolling through dozens of stub lines. Resizing the terminal does not help, so the only workaround is none — the rendered width never matches the pane.

## Suggestion

Re-render the markdown when the view width changes, the same way regression_plan_form.go showPreview does with detailsPanel.onResize; compute textViewWidth after layout, not at first paint.

## Evidence

- Report: `RPT-01MASFVM383KVR3J8GSWKZ4FZP`
- Control: `main.details`
- `action-log`: `steps.jsonl`
- `screen-step-000007-after`: `screens/step-000007-after.json`

<!-- tasking-ux:fingerprint=8f26d7c3a580af44abb116fe6dd72ddba91c96d1b0430e74acf086a3041ec0e9 -->
