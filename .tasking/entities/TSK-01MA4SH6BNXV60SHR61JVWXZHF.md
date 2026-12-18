---
schema: 1
id: TSK-01MA4SH6BNXV60SHR61JVWXZHF
kind: task
title: MCP-подбор родителя для новой задачи или бага
priority: 300
parent: STO-01MA4RJTZ9EQ1N22NKQHZVTF7V
created_at: 2026-12-18T14:40:09.077959892Z
updated_at: 2026-12-18T15:19:08.91974716Z
completed_at: null
deleted_at: null
---

Добавить read-only typed MCP-инструмент `tasking_find_parent_candidates`, который по черновику новой `task` или `bug` находит подходящие по смыслу существующие сущности для вложения.

## Вход

- Обязательные `kind` (`task` или `bug`) и `title`; optional `description`, `ancestor_id`, `limit`, `min_score`.
- Для task прямыми кандидатами являются только активные story, для bug — только активные task без ограничения leaf-правил создания.
- Epic и story допускаются в результате как ancestor/branch context и помогают объяснить выбор, но никогда не выдаются как допустимый parent вопреки доменной иерархии.
- Done/deleted parents исключаются; unsupported kind и пустой title дают typed `invalid_argument`.

## Алгоритм и результат

- Использовать общий локальный детерминированный similarity service: Unicode/case/whitespace normalization, title/description, kind, ancestor chain и структурная близость, без LLM и сетевых вызовов.
- Вернуть ранжированные candidates с допустимым `parent_id`, kind, полным ancestor chain, score, matched fields/terms, reasons и текущим состоянием.
- Сортировать по score с детерминированными tie-breakers; повторный вызов при неизменных данных воспроизводит результат. Инструмент не создаёт сущности, не меняет parent и не выполняет скрытого `tasking_create`.

## Проверки

Покрыть query/service и реальный stdio MCP вызов для task→story и bug→task, русские и английские черновики, пустой результат, limit/min_score, done/deleted и ошибки схемы. Добавить регрессионный тест, что epic не предлагается как прямой parent, а последующий `tasking_create` с рекомендованным `parent_id` проходит доменную валидацию. Обновить README.md и PLAN.md, выполнить стандартные test/race/vet/build/coverage-проверки.
