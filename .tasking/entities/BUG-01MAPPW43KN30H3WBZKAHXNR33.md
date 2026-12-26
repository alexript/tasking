---
schema: 1
id: BUG-01MAPPW43KN30H3WBZKAHXNR33
kind: bug
title: 'Форма переноса: done-сущности доступны в селекторе родителя, отказ только при Save'
priority: 40
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: 'Дубликат BUG-01MAPR2R8AVWT2MT774VDGVWMK, исправленного коммитом 1580b88 (2026-12-25): в updateParents (internal/tui/forms.go:335) done-сущности исключены из кандидатов родителя, кроме текущего родителя перемещаемой сущности (он остаётся в списке для корректного отображения). Проверено: TestParentDropdownExcludesDoneParents (internal/tui/forms_test.go) проходит — формы create/move не содержат done-родителей, SimulationScreen-тест добавлен в 1580b88. Отдельный коммит не требуется.'
created_at: 2026-12-25T13:40:01.267966303Z
updated_at: 2026-12-26T12:58:41.694929382Z
completed_at: 2026-12-26T12:58:41.694929382Z
reopened_at: null
deleted_at: null
---

## Проблема

В UX-сессии move-entity (сессия UXS-01MAPNNN0JE4JV3K8X049R94A2, снимки screen-step-000003-after и screen-step-000011-after) выявлено: селектор родителя в форме переноса (m) показывает done-сущности среди кандидатов — для переноса task в dropdown входит «Done story», для переноса subtask/bug — «Done task» и «Done story task». Deleted-сущности при этом корректно исключены. Выбор done-родителя возможен, и только сохранение (Save) отклоняет его ошибкой «invalid parent: ... is complete» (проверено на шаге 11).

## Влияние

Пользователь может выбрать заведомо невалидного родителя и узнать об этом только на Save. Это лишний цикл «выбрал → сохранил → ошибка → переоткрыл форму» и несогласованность с политикой кандидатов зависимостей, где done/deleted исключены из списков.

## Направление исправления

Исключить done-сущности из списка кандидатов родителя в форме переноса (тем же фильтром состояний, что исключает deleted), либо визуально помечать их как недоступные. Добавить SimulationScreen-тест: форма переноса не содержит done-родителей.

## Ссылки

- Сессия: UXS-01MAPNNN0JE4JV3K8X049R94A2, evidence screen-step-000003-after, screen-step-000011-after
- Отчёт: RPT-01MAPNNN0JE4JV3K8X049R94A2
