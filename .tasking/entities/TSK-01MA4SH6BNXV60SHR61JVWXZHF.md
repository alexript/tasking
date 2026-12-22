---
schema: 1
id: TSK-01MA4SH6BNXV60SHR61JVWXZHF
kind: task
title: MCP-подбор родителя для новой задачи или бага
priority: 300
parent: STO-01MA4RJTZ9EQ1N22NKQHZVTF7V
result: |-
    Реализован read-only MCP-инструмент tasking_find_parent_candidates (коммит 0299b45).

    ## Что сделано
    - internal/query/parent_candidates.go: query.ParentCandidates — детерминированный подбор родителей: task → активные story, bug → активные task; done/deleted исключены; unsupported kind и пустой title дают ошибки; фильтры limit/min_score/ancestor_id (неизвестный ancestor → пустой список). Скоринг на общем similarity-сервисе: title 0.40 и description 0.25 (взвешенный Dice с IDF по индексному корпусу), kind 0.10 (совместимость kind кандидата с ожидаемым родителем), ancestry 0.25 (Dice черновика с titles цепочки предков). Tie-breakers: score desc → priority asc → created_at asc → ID asc; повторный вызов воспроизводим.
    - query.ExpectedParentKind/EffectiveParentCandidateOptions экспортированы; candidates возвращают Entity, цепочку предков (корневой epic → прямой родитель), Score и 4 объяснимых фактора (title/description/kind/ancestry).
    - internal/service/parent_candidates.go: обёртка FindParentCandidates под RLock.
    - internal/mcpserver/parent_tools.go: typed tool с echo draft kind/title, defaults (limit, min_score, parent_kind), ParentCandidateView {parent_id, entity, ancestors, score, reasons}; пустой title и невалидные limit/min_score/kind → structured invalid_argument; отсутствие title отклоняется на уровне input schema SDK.
    - Регистрация в registerReadTools.

    ## Тесты
    - query: ранжирование/лимит, bug→task с ancestry-фактором, исключение done/deleted, ancestor-фильтры (включая ветку без задач и неизвестный ID), tie-breakers и стабильность, min_score, русский черновик, валидация входа, defaults.
    - service: сквозной вызов для task→story и bug→task, свежесть при мутациях (завершение story через завершение единственного ребёнка, создание новой story), валидация.
    - mcpserver: stdio/in-memory вызовы task→story и bug→task (en+ru), defaults и echo, стабильность порядка, фильтры, пустой результат на пустом проекте, 8 structured invalid_argument + schema-ошибка отсутствующего title; регрессия: epic/story не предлагаются прямыми родителями, а tasking_create с рекомендованным parent_id проходит доменную валидацию; TestFindParentCandidatesStdioEndToEnd — реальный stdio-процесс собранного бинарника.
    - Проверки: gofmt, go test ./..., go test -race ./..., go vet ./..., go build ., coverage 83.7% (check-coverage OK); покрытие новых функций 84–100%.

    ## Документация
    - README.md: tool добавлен в список Read-инструментов + абзац с описанием входа, фильтров, алгоритма и гарантий.
    - План-документ DOC-01MAC8TJ9VF5KXW9BJE899823Z (раздел 7.2): добавлена строка про tasking_find_parent_candidates.
created_at: 2026-12-18T14:40:09.077959892Z
updated_at: 2026-12-22T09:00:55.813619593Z
completed_at: 2026-12-22T09:00:55.813619593Z
reopened_at: null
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
