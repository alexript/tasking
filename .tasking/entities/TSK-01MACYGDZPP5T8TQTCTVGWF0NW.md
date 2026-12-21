---
schema: 1
id: TSK-01MACYGDZPP5T8TQTCTVGWF0NW
kind: task
title: Добавить Ctrl+Left/Ctrl+Right для сворачивания и разворота ветвей дерева
priority: 10
parent: STO-01MAC8ZM7Q2WY1S7EC3V37NZ1K
result: ActionExpand/ActionCollapse получили вторые bindings Ctrl+Right/Ctrl+Left. В tcell v2.13.10 отдельных KeyCtrlRight/KeyCtrlLeft нет, поэтому KeyBinding расширен ModMask и использует KeyRight/KeyLeft + ModCtrl; обычные Left/Right по-прежнему прокручивают только третью колонку дерева. Hints и UX snapshots используют общий keyBindingName с модификаторами, действие остаётся одной подсказкой. Тесты проверяют byKey без конфликтов, работу при фокусе Details, main-only scope, collapsed в Session и восстановление после перезапуска, видимость потомка на SimulationScreen, -/+/space через существующие тесты и help suffix на 120/80. README и UX-описание демо обновлены, UX-сценарии без отдельных criteria по bindings не менялись. docs/demo.tape содержит Ctrl+Left/Ctrl+Right, GIF перезаписан и проверен по кадрам. Пройдены gofmt, go test ./..., go vet ./..., go build ., UX-прогоны и coverage 82.8% при минимуме 60%. go test -race недоступен на windows/arm64.
created_at: 2026-12-21T18:41:02.4540398Z
updated_at: 2026-12-21T21:30:10.9589186Z
completed_at: 2026-12-21T21:30:10.9589186Z
reopened_at: null
deleted_at: null
---

## Текущее поведение
Сворачивание/раскрытие выбранной ветви дерева выполняется глобальными действиями `-` (ActionCollapse → `setSelectedBranchExpanded(false)`) и `+` (ActionExpand → `setSelectedBranchExpanded(true)`, internal/tui/navigation.go:23-28), а также переключением по пробелу/Enter (`SetSelectedFunc`, internal/tui/app.go:193-198). Клавиши Left/Right в дереве заняты горизонтальной прокруткой (internal/tui/tree.go:37-50).

## Целевое поведение
Дополнительно к существующим клавишам:
- **Ctrl+Left — свернуть** выбранную ветвь;
- **Ctrl+Right — развернуть** выбранную ветвь.

Поведение идентично `-`/`+`, включая синхронизацию `Session.Collapsed` и восстановление после перезапуска.

## Требования
- Добавить биндинги к существующим действиям ActionCollapse/ActionExpand (второй элемент в `Keys`), а не создавать новые действия: подсказка в строке состояния остаётся одной для действия (internal/tui/actions.go:85-109 выводит все клавиши через `tcell.KeyNames`).
- Учесть, что `tcell` доставляет Ctrl+стрелки как отдельные ключи (`KeyCtrlLeft`/`KeyCtrlRight`) — конфликтов с горизонтальной прокруткой и `KeyBinding`-картой нет; проверить отсутствие конфликта в `byKey` (Register, actions.go:59-63).
- Проверить вместимость строки подсказок на 80×24 (`fitHints`, internal/tui/status.go:40): удлинение подсказок не должно прятать важные хинты.
- Действия остаются scoped к странице main (internal/tui/navigation.go:74-85) и работают при фокусе на дереве и остальных контролах основного экрана.
- Тесты tcell.SimulationScreen: Ctrl+Left сворачивает выбранную ветвь и пишет её в `Session.Collapsed`, Ctrl+Right разворачивает и убирает из списка; `-`/`+` и пробел работают как прежде.
- По правилу «Interface demo GIF» из AGENTS.md обновить `docs/demo.tape` и перезаписать `docs/demo.gif` через vhs (меняются key bindings); README-таблицу клавиш дополнить; UX-сценарии со списком bindings проверить и при изменении повысить версии, baselines не править.

## Критерий готовности
Ctrl+Left/Ctrl+Right сворачивают/разворачивают выбранную ветвь во всех состояниях основного экрана, состояние переживает перезапуск, подсказки читаемы на 120×40 и 80×24, сценарии tcell.SimulationScreen и UX-прогоны проходят, стандартные проверки (gofmt, test, race, vet, build, coverage) зелёные, demo.gif и README обновлены.
