---
schema: 1
id: BUG-01MB3DB33C4KEH5KZ387SZVBZQ
kind: bug
title: focusedForm.Draw затирает Error-цвет label поля при ошибке валидации
priority: 50
parent: TSK-01MAXWHYK20ANBQYV72D6H8TVZ
result: |-
    Исправлено в `focusedForm` явным состоянием ошибки поля. Коммит: `9d898d3` (`fix(tui): preserve validation error label color in focusedForm`).

    Что изменено:
    1. `internal/tui/focused_form.go`:
       - В `focusedForm` добавлена карта `fieldErrors map[tview.FormItem]bool` и методы `SetFieldError(item, hasError bool)` и `ClearFieldErrors()`.
       - Выбранный и зафиксированный в комментариях тип: приоритет `Error` над обоими цветами (`Muted` и сфокусированным `Highlight`) — в `Draw` для отмеченного элемента `labelColor` всегда `colors.Error`. Контраст пары `Error on PrimitiveBackgroundColor` >= 4.5 гарантирован общей матрицей `textContrastPairs` (`"error"`, проверяется `TestBuiltinControlContrast`).
    2. Подключены обе формы с ошибками валидации:
       - `RegressionPlanForm.markTitleError` вызывает `f.Form.SetFieldError(f.title, true)` (и сохраняет `SetLabelColor` для немедленного состояния), `clearFieldErrors` вызывает `f.Form.ClearFieldErrors()` и сбрасывает цвет label на `Muted`.
       - `RegressionCaseForm.markError` вызывает `f.Form.SetFieldError(item, true)`, `clearFieldErrors` вызывает `f.Form.ClearFieldErrors()` и сбрасывает цвета всех полей на `Muted`. Благодаря общему механизму `focusedForm` цвет ошибки теперь не затирается при `Draw` ни для `InputField`, ни для `scrollableTextArea` (которые раньше теряли `SetLabelStyle` при `SetFormAttributes` в `Draw`).

    Проверки:
    - Новый тест `internal/tui/focused_form_error_test.go` (`TestFocusedFormKeepsErrorLabelColorAcrossDraws`) на `tcell.SimulationScreen` в разрешениях 120×40 и 80×24 использует реальный маршрут валидации `save()` на пустом заголовке плана, пустом заголовке кейса и пустом expected result кейса:
      - непустой набор символов label ошибочного поля имеет цвет `Error` на `PrimitiveBackgroundColor` (контраст >= 4.5) после каждого из нескольких подряд идущих `Draw` как вне фокуса (фокус на соседнем видимом поле), так и при фокусе на самом ошибочном поле;
      - проверены и `InputField` (`title`), и `scrollableTextArea` (`expected`);
      - после `clearFieldErrors()` label возвращается к `Muted` (вне фокуса) и `Highlight` (в фокусе). Для проверок на 80×24 учтена реальная прокрутка формы при фокусе на нижних полях (фокус ставится на соседние видимые поля `preconditions`/`steps`, чтобы проверяемый label оставался в viewport).
    - Стандартные проверки: `gofmt`, `go test ./...`, `go vet ./...`, `go build`, полный `go test -race ./...` (`RACE_EXIT=0`), покрытие 86.1% (`scripts/check-coverage.sh` пройден). Новые методы `ClearFieldErrors` 100%, `Draw` 96.7%, `SetFieldError` 80%. Временные файлы удалены, дерево чистое.
    - UX: после пересборки обоих бинарников и перезапуска MCP (`server_stale=false`, `server_commit=9d898d3`) прогнан `tasking_ux_replay` сценария `regression-plan-newcomer` (включает `validation_error_visible` для невалидного включённого кейса): отчёт `RPT-01MB45RM95PRGBC9VXRPXAZ56A` — `goal=true`, `source_goal=true`, все критерии `same`/`current_achieved` (`bad=[]`). `tasking_ux_compare` с отчётом baseline: `regressed=[]`, `new=[]`, `incompatibilities=[]`. Перезапись baseline из этой задачи не выполнялась — она явно закреплена за отдельной подзадачей `SUB-01MB1GXZG5HKEM5N0ZSVRAJES3` (и теперь, по правилам закрытого `BUG-01MB40FK2KH0WSXKYFD9MH79QQ`, должна делаться из fresh finished прогона, а не из replay-отчёта без opt-in). GIF/tape не менялись (ошибка валидации пустого заголовка в них не показывается).
created_at: 2026-12-30T12:03:33.612010913Z
updated_at: 2026-12-30T19:10:35.753572886Z
completed_at: 2026-12-30T19:10:35.753572886Z
reopened_at: null
deleted_at: null
---

Найдено при анализе матрицы цветов форм (TSK-01MAXWHYK20ANBQYV72D6H8TVZ).

## Механизм
- `RegressionPlanForm.markTitleError` (regression_plan_form.go:429) и `RegressionCaseForm.markError` → `colorizeLabel(item, Error)` (regression_case_form.go:150-166) выставляют цвет подписи поля через `SetLabelColor(Error)` / `SetLabelStyle`.
- Но на каждом кадре `focusedForm.Draw` (internal/tui/focused_form.go:59-69) вызывает `item.SetFormAttributes(labelWidth, labelColor, ...)` с жёстко заданным `labelColor = Muted` (или `Highlight` для сфокусированного item), перезаписывая установленный Error-цвет подписи уже в следующем draw.

## Влияние
Цветовой сигнал ошибки в конкретном поле формы не виден (остаётся только текст сообщения об ошибке в Status/диагностике). Контраст самого Error-текста при этом проверен отдельной парой `Error on PrimitiveBackground` (проходит во всех встроенных темах).

## Что сделать
Согласовать с focusedForm явное состояние ошибки поля (или флаг/мапу ошибочных полей в focusedForm), чтобы labelColor для такого поля оставался `Error` (либо приоритет Error над Muted/Highlight — решить и зафиксировать), и при этом проходил контраст `Error on PrimitiveBackgroundColor` (>= 4.5:1, проверяется TestBuiltinControlContrast). Покрыть SimulationScreen тестом: ошибка валидации plan/case title сохраняет цвет label Error после повторного Draw и сбрасывается при clearFieldErrors.
