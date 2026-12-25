---
schema: 1
id: SUB-01MAPWNQV16M108VSXCGDK8MVW
kind: subtask
title: 'Ядро: централизованная подсветка полей форм в styleForm/resourceFormBase'
priority: 10
parent: TSK-01MAPR05HCX0CKBRJKKQJGDSSQ
created_at: 2026-12-25T15:21:23.55308843Z
updated_at: 2026-12-25T15:21:23.55308843Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Что сделать

Реализовать единое централизованное решение визуального отделения полей в диалогах TUI без пустых строк:

- Выбрать подход (подсветка строки сфокусированного поля, усиление контраста подписей, фон строки элемента и т.п.) и обосновать компромисс «разделение ↔ плотность».
- Точка применения: `styleForm` (internal/tui/presentation.go) и общий каркас `resourceFormBase` (internal/tui/resource_form.go). Дублирования стилизации не допускать.
- Минимум охвата: плотные формы (internal/tui/settings.go, internal/tui/agent_settings.go); единообразно для остальных форм: forms.go, persona_form.go, scenario_form.go, fixture_form.go, criteria_form.go, regression_plan_form.go, regression_case_form.go, group_forms.go, group_assignment.go, search.go.
- Только семантические цвета из internal/theme, согласованно во всех темах. Локализация и идентификаторы контролов не меняются.

## Проверки

- tcell.SimulationScreen (120×40 и 80×24): поля визуально различимы, Tab/Backtab и фокус работают, вид согласован между диалогами.
- gofmt, go test ./..., go test -race ./..., go vet ./..., go build .

## Критерий готовности

Поля в диалогах визуально отделяются друг от друга без пустых строк; решение применяется единообразно; стандартные проверки зелёные.
