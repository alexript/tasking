---
schema: 1
id: BUG-01MB3DB33C4KEH5KZ387SZVBZQ
kind: bug
title: focusedForm.Draw затирает Error-цвет label поля при ошибке валидации
priority: 50
parent: TSK-01MAXWHYK20ANBQYV72D6H8TVZ
created_at: 2026-12-30T12:03:33.612010913Z
updated_at: 2026-12-30T12:03:33.612010913Z
completed_at: null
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
