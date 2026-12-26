---
schema: 1
id: BUG-01MAS79CWGFP2W27C962814YZ8
kind: bug
title: 'Группы: клавиатурный выбор заголовка группы не делает group.rename доступным (нужен клик мышью)'
priority: 40
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: 'Исправлено в коммите c92a1a1. Причина: guard в InputHandler дерева (internal/tui/tree.go) пытался вернуть currentNode на эпик ПОСЛЕ того, как base-обработчик tview уже синхронно перешёл на заголовок группы и вызвал changed → showGroupNode; SetCurrentNode не дублирует changed, поэтому детали показывали группу, а GetCurrentNode() (и Available group.rename/group.assign по нему) оставался на эпике — до следующей перерисовки окно было рассогласованным, R молча игнорировался. Guard фактически не работал как задумано (перемещение в tview обрабатывается синхронно в конце InputHandler, а не откладывается до Draw). Решение: guard удалён — boundary Up теперь штатно выбирает заголовок группы/секции, как клик мышью или Down: currentNode, детали и group.rename согласованы, заголовки всех групп доступны с клавиатуры через Up. Тесты: TestTreeUpAtFirstEntitySelectsGroupHeader (обновлён под новое поведение), TestTreeUpToGroupHeaderEnablesGroupRename (Up на заголовок → ActionGroupRename доступен, R открывает форму переименования — SimulationScreen). Проверки: go test ./... (весь tui включая старые тесты навигации), go vet, go build — зелёно. UX-baselines не затронуты: ни один существующий baseline не нажимал Up на групповой границе (grouping-newcomer обходился Down/кликами, фикстуры остальных сценариев без групп).'
created_at: 2026-12-26T13:05:22.320747794Z
updated_at: 2026-12-26T15:22:33.610192492Z
completed_at: 2026-12-26T15:22:33.610192492Z
reopened_at: null
deleted_at: null
---

## Проблема

В UX-сессии grouping-newcomer (сессия UXS-01MAS6XRVHN3EXCVVJNWBE906K, отчёт RPT-01MAS6XRVHN3EXCVVJNWBE906K, finding FND-000001, evidence screen-step-000026-after) выявлено: после клавиатурной навигации Up с epic-узла на заголовок группы (Research) детали показывают сводку группы (ID GRP-…), но действие group.rename остаётся недоступным (binding enabled=false), и клавиша R не открывает форму переименования. Клик мышью по той же строке группы сразу делает group.rename доступным.

## Влияние

Пользователь клавиатуры не может переименовать группу после навигации стрелками: панель деталей показывает группу, действие недоступно, требуется мышь. Несогласованность между узлом, чьи детали показаны, и Tree.GetCurrentNode(), по которому вычисляется Available.

## Направление исправления

Синхронизировать Tree.GetCurrentNode() с узлом, выбранным стрелками, либо вычислять Available group.rename/group.assign по узлу, чьи детали показаны. Добавить SimulationScreen-тест: после Up на group-узел ActionGroupRename доступен.
