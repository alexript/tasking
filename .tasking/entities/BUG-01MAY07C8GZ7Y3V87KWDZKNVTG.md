---
schema: 1
id: BUG-01MAY07C8GZ7Y3V87KWDZKNVTG
kind: bug
title: Декомпозиция бага создаёт подзадачи и теряет семантику исправления ошибки
priority: 300
parent: TSK-01MARP0K05AQ02VE2DBS27HDNM
result: |-
    Исправлено в коммите 07e2a8f (документ плана обновлён серверным коммитом c41e07f; бинарники `/home/alexript/go/bin/tasking` и `/home/alexript/bin/tasking` пересобраны на HEAD 07e2a8f). Прежний черновой result с ошибочным хешем 4c16d9d перезаписан этим полным описанием.

    Что изменено:
    1. Сервис (`internal/service/decompose.go`):
       - `DecomposeSubtaskBatch` при `source.Kind == domain.KindBug` передаёт в общий batch-stage `draftKind = domain.KindBug` (для subtask и task — `domain.KindSubtask`, поведение задач и подзадач неизменно).
       - `buildBatchEntities` создаёт элементы через `domain.NewEntity(draftKind, ...)` и при отсутствии явного приоритета драфта берёт `default_priority.bug` для багов (`default_priority.subtask` для подзадач).
       - `batchSourceCompletion` получает `kind` и флаг `explicitResult`: резолюция по умолчанию для бага без явного `source_result` формируется из реальных ID всех элементов результата (`out.Created` + `out.NoOps`, отсортированных для детерминизма) в формате `Decomposed into fix bugs: BUG-..., BUG-...`. Явный `source_result` переопределяет её без изменений; пустой результат по-прежнему отклоняется. Для подзадач дефолт `Decomposed` сохранён.
       - Сохранены механики: одна транзакция под project lock, fingerprint-маркер в описании (`tasking-decompose:fingerprint=...:index=...`), dedup по маркеру с `no_op` и отказом при многозначном совпадении, `depends_on` индексы с обнаружением циклов и переводом в реальные ID созданных багов (у `kind=bug` `CanHaveDependencies()=true`), завершение исходного бага через `domain.Complete` (state `done`) и автозавершение родителя при завершении всех остальных детей.
       - Экспортируемые имена методов (`DecomposeSubtaskBatch`, `CreateSubtaskBatch`, `SubtaskBatchDraft`) сохранены ради совместимости API; док-комментарии приведены к фактической семантике.
    2. Планировщик (`internal/query/plan_decomposition.go`): предупреждение для bug теперь явно говорит `decomposing a bug creates sibling fix bugs under the parent task <id> and completes the source bug with a decomposition result listing the fix bug IDs` (алгоритм и версия fingerprint не менялись).
    3. MCP (`internal/mcpserver/plan_tools.go`, `decompose_tools.go`, `read_tools.go`):
       - В `tasking_plan_decomposition` добавлено поле `draft_kind` (`bug` для источника-бага, иначе `subtask`).
       - В `planned` превью `tasking_decompose_task` добавлено поле `kind` создаваемого элемента (`bug` или `subtask`) и в dry-run, и в apply-выводе.
       - Обновлены `jsonschema` описание `source_result` и описания инструментов `tasking_plan_decomposition` и `tasking_decompose_task`.
    4. Документация: `docs/mcp-server.md` (оба абзаца планирования и применения декомпозиции — создание fix-багов, резолюция со списком ID, `draft_kind`/`kind`, `default_priority.bug`), `AGENTS.md` (раздел декомпозиции перед выполнением) и продуктовый план `DOC-01MAC8TJ9VF5KXW9BJE899823Z` (строки `tasking_plan_decomposition` и `tasking_decompose_task`, включая ранее не обновлённые версии допуска `bug`). `tasking_validate` — `valid=true`.

    Тесты:
    - `internal/service/decompose_test.go`:
      - `TestDecomposeBugBatchCreatesSiblingsAndCompletesSource` обновлён: 3 созданных элемента имеют `Kind == KindBug` и `ParentID == taskID`, содержат fingerprint-маркер; драфты с `nil` приоритетом получили `default_priority.bug = 20`, явный приоритет 7 сохранён; `depends_on` третьего черновика связаны с ID первых двух созданных багов; исходный баг имеет `CompletedAt` и `state=done`, его `Result` начинается с `Decomposed into fix bugs:` и содержит ID всех созданных багов; родитель в `state=open`; `Validate()` без замечаний. Проверка `TestDecomposeSubtaskBatch*` подтверждает, что для подзадач всё прежнее (`KindSubtask`, `Decomposed`).
      - Новый `TestDecomposeBugBatchUsesBugDefaultPriorityAndCustomResult` с `default_priority.bug=31` и `default_priority.subtask=12`: при `nil` приоритете берётся 31 (не 12); явный `source_result` сохраняется при создании новых багов (с уникальными маркерами); повторный план с теми же маркерами даёт 0 created и 3 `no_op` по существующим багам, а дефолтная резолюция из `NoOps` тоже содержит все 3 ID багов — проверены обе ветки сбора ID и сохранность fingerprint/dedup.
    - `internal/mcpserver/decompose_tools_test.go` (`TestDecomposeBugToolPlansSiblingsAndCompletesSource`): проверяет новое предупреждение `sibling fix bugs`, `plan.DraftKind == bug`, `kind=bug` в каждом `planned` dry-run и в каждом `Created` с `ParentID == taskID`, закрытие источника со списком ID и ошибку повторной декомпозиции уже закрытого бага (`invalid_argument`).
    - `internal/query/plan_decomposition_test.go` (`TestPlanDecompositionAcceptsBug`): проверяет новое предупреждение.

    Проверки:
    - Целевые тесты декомпозиции в `service`, `query`, `mcpserver` — зелёные.
    - `gofmt`, `go vet ./...`, полный `go test ./... -count=1`, `go build .` — прошли.
    - Последовательный `go test -race -p 1 -timeout 20m ./internal/service ./internal/query ./internal/mcpserver -count=1` — `rc=0` (0 DATA RACE, 0 падений).
    - Полное покрытие `go test -covermode=atomic -coverprofile=coverage.out ./...` + `scripts/check-coverage.sh` — 86.2% (минимум 60%), `rc=0`.
    - `git status` чистый, рабочее дерево без незакоммиченных изменений.
created_at: 2026-12-28T09:38:08.272538863Z
updated_at: 2026-12-31T01:12:07.929011473Z
completed_at: 2026-12-31T01:11:50.599285361Z
reopened_at: null
deleted_at: null
---

## Текущее поведение

После разрешения декомпозиции багов (TSK-01MARP0K05AQ02VE2DBS27HDNM, коммит 8bd3d8c) tasking_plan_decomposition / tasking_decompose_task для kind=bug планируют черновики как sibling-subtasks под родительской задачей: apply создаёт их как kind=subtask и закрывает исходный баг резолюцией по умолчанию «Decomposed».

## Почему это дефект

Баг — запись о существующей ошибке с собственной семантикой: ошибка воспроизводится, исправляется и проверяется регрессией. Когда трудоёмкое исправление бага декомпозируется, его части превращаются в подзадачи — и семантика «исправление ошибки» теряется:

- каждая часть становится безликой подзадачей, хотя фактически тоже является исправлением ошибки и должна оставаться записью kind=bug (поиск/отчётность по багам эти части больше не видят);
- исходный баг закрывается резолюцией «Decomposed», которая не фиксирует факт исправления ошибки, а reopen такой цепочки не выражает воспроизведение ошибки;
- дерево внутри бага показывает «работу», а не «ошибки», что противоречит разделению kind в домене (bug вводится именно для ошибок).

## Ожидаемое поведение

Части декомпозиции бага создавать как sibling-записи kind=bug под той же родительской задачей (маршрутизация под parent-task уже существует), сохраняя механику fingerprint/dedup/depends_on/автозавершения источника. Резолюцию закрытия исходного бага согласовать с новой семантикой (например, указывать созданные баги-исправления). Решение зафиксировать в плане проекта и docs/mcp-server.md; обновить тесты TestDecomposeBug*.

## Влияние

Семантическая: отчётность по ошибкам искажается, смысл kind размывается; обходного пути через текущий инструмент нет (черновики всегда kind=subtask).
