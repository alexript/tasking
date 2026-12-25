---
schema: 1
id: BUG-01MAPR1RGWWQX88ENTHAQ9BBAF
kind: bug
title: 'UX evaluator: критерии видимости в дереве проверяются по value контрола main.entities (только ID выбранной сущности)'
priority: 30
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: 'Исправлено. ControlSnapshot получил опциональное поле text (internal/ux/types.go), драйвер заполняет его для main.entities списком развёрнутых узлов дерева (internal/tui/ux_controls.go, expandedTreeText; Value по-прежнему ID выбранной сущности), эвалютор (internal/ux/report.go EvaluateCriterionAt) при несовпадении Expected с Value подписывает проверку по control.Text до провала. Старые отчёты без text ведут себя как раньше (поле omitempty, обратная совместимость). Тесты: evaluator — tree control expected matches/absent rendered text (internal/ux/criteria_test.go); драйвер — TestUXTreeControlExposesRenderedNodeText (текст дерева содержит Epic/Story/Task title, Value = выбранный ID). Заодно исправлен порядковый флак в TestDependencyEditorTypingWithExistingDependenciesNeverTriggersShortcuts (порядок DependsOn ID-сортирован, сравнение как множество). Проверки: go test ./..., go vet ./..., go build . зелёные. Коммит e6f348c. Ограничение: в захват text входят развёрнутые узлы, даже если прокрутка скрыла их с экрана; критерии «строка на экране» по-прежнему можно задавать через page text.'
created_at: 2026-12-25T14:00:34.588952796Z
updated_at: 2026-12-25T19:43:16.54949961Z
completed_at: 2026-12-25T19:43:16.54949961Z
reopened_at: null
deleted_at: null
---

## Проблема

В UX-сессии move-entity (сессия UXS-01MAPQ0V58RCARF74BXQH7PGY7, отчёт RPT-01MAPQ0V58RCARF74BXQH7PGY7) все три перемещения выполнены и видны в финальном дереве: Movable task под Target story, Movable subtask и Movable bug под Target task. Эвалютор пометил критерии task_moved, subtask_moved, bug_moved как failed, записав в actual только ID выбранной сущности (BUG-01MAPQ0V485JCN1YAD8B9QBAKP) из поля value контрола main.entities.

## Причина (наблюдаемая)

Критерии с control_id main.entities и expected «Movable task»/«Movable subtask»/«Movable bug» проверяются по полю value контрола role=tree. Это поле содержит только ID выбранной сущности, а не текст дерева, поэтому проверка видимости строки в дереве не может выполниться ни на одном снимке. Заголовок дерева при этом присутствует в тексте страницы (поле text снимка).

## Влияние

Любой сценарный критерий «сущность видна в дереве» для контрола main.entities будет ложно провален, хотя поведение корректно. goal_achieved=true при failed_criteria>0 снижает доверие к метрикам (см. также BUG-01MAPJ912BP5M7QQ4JWB09T27S о потере связи criteria→step snapshots).

## Направление исправления

Для критериев видимости в дереве читать текст страницы/снимка (или список строк дерева), а не value контрола role=tree. Добавить регрессионный тест эвалютора на критерий с control_id=main.entities.

## Ссылки

- Отчёт: RPT-01MAPQ0V58RCARF74BXQH7PGY7 (criteria: task_moved, subtask_moved, bug_moved, evidence screen-final)
- Сценарий: move-entity
