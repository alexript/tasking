---
schema: 1
id: BUG-01MASKW380B0RGTQHN8FJCZ9N3
kind: bug
title: 'UX trash-restore: trash list has no keyboard focus — Down/r/Enter do nothing, restore works only by mouse'
priority: 10
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: 'Исправлено в c8ea8a6. Причина: клик по записи корзины вызывает selected-колбэк, внутри которого восстановление перестраивает список (запись исчезает), но tview присваивает currentItem = кликнутый индекс ПОСЛЕ возврата из колбэка — индекс оказывался за пределами укороченного списка. После этого Enter/r молча восстанавливали ничего (RestoreAt отсекал выход за границу), работали только Esc и повторные клики; внешне список выглядел нормально. Подтверждено прямым воспроизведением на живом MCP-сервере (t → click(20,5) → ''r'' — no-op; дискриминатор ''q'' показал, что события доходят до приложения). Исправление: обёртка clampingList для списков корзины сущностей и групп — clamp currentItem после каждого mouse-события; дополнительно clamp индекса в RestoreSelected обоих экранов. Регрессионный тест TestTrashKeyboardRestoreAfterClick гоняет настоящий UX-драйвер: клик-восстановление, затем ''r'' и (второй сессией) Enter — без фикса падает, с фиксом зелёный. Проверки: gofmt, go test ./..., go vet ./..., go build . — все зелёные. Замечания: 1) baseline trash-restore (RPT-01MASKFHEJ45EBVCDPE84VR2K2) записан до фикса и содержит этот дефект как наблюдаемое поведение — после пересборки и перезапуска MCP-сервера его нужно перезаписать свежим прогоном сценария; 2) в процессе диагностики сессия UXS-01MASP9ASTS6BFFKX3431P0BQP была остановлена клавишей ''q'' и осталась висеть как session_active — новые UX-сессии на этом сервере заблокированы до перезапуска MCP (стоит добавить обработку/очистку таких мёртвых сессий).'
created_at: 2026-12-26T16:45:17.952290057Z
updated_at: 2026-12-26T17:51:59.720449089Z
completed_at: 2026-12-26T17:51:59.720449089Z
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
