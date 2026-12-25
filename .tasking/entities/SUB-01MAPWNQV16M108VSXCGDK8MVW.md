---
schema: 1
id: SUB-01MAPWNQV16M108VSXCGDK8MVW
kind: subtask
title: 'Ядро: централизованная подсветка полей форм в styleForm/resourceFormBase'
priority: 10
parent: TSK-01MAPR05HCX0CKBRJKKQJGDSSQ
result: |-
    Реализовано (коммит 3bf7045).

    ## Подход и компромисс «разделение ↔ плотность»

    Выбрана подсветка всей строки элемента: каждая строка поля рисуется непрерывной лентой «подпись+поле» цветом фона поля (ContrastBackgroundColor), подпись сфокусированного поля — Highlight, остальных — Muted. Дополнительных строк не добавляется (ItemPadding остаётся 0), вертикальный размер форм не изменился. Цвета только семантические из internal/theme, идентификаторы контролов и локализация не тронуты.

    ## Что сделано

    - Новый internal/tui/focused_form.go: обёртка focusedForm над *tview.Form с переопределённым Draw — после отрисовки формы каждая строка элемента перекрашивается в фон поля и перерисовывается с цветом подписи по фокусу. Обход в обратном порядке: открытый список DropDown, перекрывающий строки ниже, остаётся поверх лент. Внеэкранные элементы пропускаются (клиппинг по inner rect).
    - Централизация: все диалоговые формы (resourceFormBase, entityFormView, settingsFormPanel + Settings/ButtonBar, agent settings, search Controls, group/epic-group/scenario/regression plan/regression case формы) создаются через newFocusedForm, который едино раз вызывает styleForm; дублирующие вызовы styleForm в конструкторах удалены, сигнатура styleForm сужена до *focusedForm.
    - navigation.go: acceptsRuneInput узнаёт *focusedForm.

    ## Проверки

    - gofmt, go vet ./..., go build ., go test ./... — зелёные (включая SimulationScreen-тесты 120×40 и 80×24: TestSettingsButtonsStayVisible, TestDropDownSelectionMarkerRealEventLoop и др.).
    - go test -race ./internal/tui: падает TestConfirmDeleteButtonsAreSeparatedAndSafeToClick из-за предсуществующей DATA RACE в tview Pages.RemovePage против event loop — воспроизводится на чистом дереве; зарегистрирована как BUG-01MAPXMYA3GDP5S8R488D3Y1EA.

    ## Осталось по родительской задаче

    - SUB-01MAPWNZ9NEPXAH8Q1CE4Q923B — тесты SimulationScreen на различимость/фокус (разблокирована этим коммитом).
    - SUB-01MAPWP73QNWNBDGC40P1ZQWK2 — обновление UX baselines и tape/GIF: изменение вида форм затрагивает наблюдаемый TUI, baselines для сценариев с формами дадут диффы.
created_at: 2026-12-25T15:21:23.55308843Z
updated_at: 2026-12-25T15:40:17.755440931Z
completed_at: 2026-12-25T15:40:17.755440931Z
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
