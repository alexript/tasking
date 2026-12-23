---
schema: 1
id: SUB-01MAJ0EH9S2YKP502777XPV3KW
kind: subtask
title: Скрыть корневой узел дерева с сохранением состояния
priority: 10
parent: TSK-01MAHP5J6ZQZT1V2TA7EPGXQ3V
result: 'Реализовано в коммите e1289f3 (`fix(tui): hide project root from entity tree`). Основное дерево использует штатный `tview.TreeView.SetTopLevel(1)`; собственные колонки, indent и горизонтальная прокрутка учитывают скрытые уровни. SimulationScreen-тест проверяет отсутствие «tasking», первый видимый group row, клавиатурную навигацию без выбора корня и восстановление selected ID/collapsed после reopen; групповая иерархия покрыта существующими тестами. Все `TestTree*` проходят, остальной `internal/tui` проходит с пропуском известного `TestExternalRegressionRunWatcherUpdatesOutcome`; `go vet ./...`, `go build .`, `git diff --check` зелёные. Полный `go test ./...` блокирует воспроизводимый Windows rename/watcher сбой, зарегистрирован BUG-01MAJ199JMAC5HC8SQFJ6P12P8. `go test -race ./...` не поддерживается окружением windows/arm64.'
created_at: 2026-12-23T17:51:09.6255488Z
updated_at: 2026-12-23T18:07:23.688159Z
completed_at: 2026-12-23T18:07:23.688159Z
reopened_at: null
deleted_at: null
---

Исследовать возможности tview.TreeView и изменить только представление internal/tui так, чтобы проектный корень «tasking» не отображался и не участвовал в навигации. Сохранить выбранный ID, expand/collapse, восстановление состояния и иерархию пользовательских групп. Добавить сценарии tcell.SimulationScreen для видимого верхнего уровня, навигации и состояния. Новые строки добавлять через localetl с последующим validate. Прогнать стандартные Go-проверки.

<!-- tasking-decompose:fingerprint=71595006e3471c612d23b4fcc71aa3f11a416c337191316964cbc422b537151d:index=0 -->
