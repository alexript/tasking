---
schema: 1
id: EPI-01MA4TZ9A26SAYY3VN11B0X3FY
kind: epic
title: Регрессионные планы для задач и багов
priority: 10
created_at: 2026-12-18T15:05:19.42684318Z
updated_at: 2026-12-25T03:56:26.3821433Z
completed_at: 2026-12-25T03:56:26.3821433Z
reopened_at: null
deleted_at: null
---

Добавить в Tasking создание, редактирование, просмотр и выполнение регрессионных планов, связанных с `task`, `subtask` и `bug`, с одинаковым поведением через TUI и MCP.

## Модель ресурсов

- Regression plan имеет стабильный `RPL-<ULID>`, `entity_id`, title, Markdown description, упорядоченные cases, created/updated/deleted timestamps и optimistic version.
- Case имеет стабильный внутри плана ID, title, preconditions, упорядоченные steps, expected result, priority и enabled/position; изменение текста и переупорядочивание не меняют ID.
- Запуск имеет `RRN-<ULID>`, plan/entity IDs, digest версии плана, timestamps, результаты cases и Markdown summary. Статусы: not_run/pass/fail/blocked/skipped; сводные счётчики вычисляются детерминированно.
- Планы и запуски хранятся как человекочитаемые Markdown с structured front matter в `.tasking/regressions`, индексы производные и восстанавливаемые.
- Одна сущность может иметь несколько планов. Связь сохраняется при rename/move, delete/restore родителя не удаляет файлы. Done допускает планирование и запуски, deleted parent делает ресурсы read-only до restore.
- Удаление планов мягкое; запуски append-only, исправление истории выполняется новым запуском. Планы не влияют на readiness, dependencies, parent completion и PickWork.

## MCP API

Добавить typed tools `tasking_regression_plan_create`, `tasking_regression_plan_list`, `tasking_regression_plan_get`, `tasking_regression_plan_update`, `tasking_regression_plan_delete`, `tasking_regression_plan_restore` и `tasking_regression_run_record`. Все mutations принимают необходимые expected versions, возвращают канонический ресурс и используют общий application service.

## TUI

С основного дерева открыть список планов выбранной task/subtask/bug, просматривать cases и историю, редактировать план и шаги с валидацией, проходить cases с результатами и формировать итоговый summary. Поддержать клавиатуру, мышь, Markdown, dirty/cancel, external conflicts, watcher, 120×40 и 80×24.

## Критерий готовности эпика

Пользователь и агент могут создать план, добавить и переупорядочить cases, выполнить прогон и увидеть одинаковые результаты в TUI и MCP после reload. Все записи атомарны и попадают в общий ChangeSet для автоматических Git-коммитов; стандартные test/race/vet/build/coverage проходят, README.md и PLAN.md документируют формат и API.
