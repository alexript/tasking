---
schema: 1
id: BUG-01MB3NHY4K4D4VC84Z2WN9ESVR
kind: bug
title: 'Replay storage_write пишет по старому ULID-пути и parent: создаёт сиротский файл вместо изменения фикстуры'
priority: 60
parent: TSK-01MB0V3HX253NQXB0NM7VRA72F
related_to:
    - TSK-01MB0JJDXG875MG2X00JSRDJR4
result: |-
    Исправлено в коммите 8c01a70 (план обновлён серверным коммитом 8a0558e).

    Решение и архитектура:
    Выбран общий путь перепривязки в `UXDriver.writeStorage` (internal/tui/ux_storage_rebind.go) — он покрывает и интерактивные `tasking_ux_action`, и `tasking_ux_replay`, не меняя интерфейс `SessionDriver` в `internal/ux`. В `App` сохраняются копии `uxFixtureEntities` и `uxFixtureDocuments` из фикстуры (рядом с уже существующим `uxEntityIDs`).

    Правила перепривязки (`rebindStorageWrite`):
    1. Для `.tasking/entities/*.md`: контент сначала парсится через `storage.ParseEntity`. Если файл с таким ID не существует или контент не парсится — оригинальный `action` возвращается без изменений (побайтово пишется в исходный путь, что сохраняет поведение `diagnostics-invalid-recovery` и намеренных повреждений).
    2. Если `parsed.ID` уже существует среди сущностей текущего сеанса — это локальная запись текущего сеанса: целевой ID совпадает, путь нормализуется к каноническому `.tasking/entities/<id>.md`, `parent` заменяется на актуальный только если пуст или отсутствует в текущем сеансе. При отсутствии реальных изменений возвращается исходный `action` (контент записывается побайтово исходными байтами).
    3. Если `parsed.ID` — устаревший ULID (не существует в текущем сеансе): целевая сущность ищется среди текущих сущностей сеанса по уникальной паре `(kind, title)` (при нескольких совпадениях сужаем до материализованных сущностей фикстуры; если кандидатов всё ещё не ровно 1 — перепривязка не выполняется, запасной вариант безопасен и не затирает чужую сущность). Для найденной цели путь заменяется на `.tasking/entities/<текущий ID>.md`, `id` — на текущий ID, устаревший/отсутствующий `parent` — на актуальный `ParentID` этой сущности в текущем сеансе. Запись сериализуется каноническим `storage.MarshalEntity` (проверка `Validate()` и формат Tasking) — имя файла гарантированно совпадает с `id` (нет `invalid_filename`).
    4. `depends_on` и `related_to` (`remapStorageIDList`): все ID, уже существующие в текущем сеансе, сохраняются в исходном порядке; устаревшие ID по порядку сопоставляются оставшимся (ещё не занятым) целям из актуальных `target.DependsOn` / `target.RelatedTo` (без `selfID`, без дублей). При равном количестве итоговое множество зависимостей в точности равно актуальному множеству целевой сущности независимо от порядка сортировки ULID. Лишние старые ID, для которых не нашлось ожидаемых целей, отбрасываются (зафиксированное правило: чужие мёртвые ULID не остаются фантомными блокерами).
    5. Для `.tasking/documents/*.md`: через `storage.ParseDocument` аналогично находится текущий документ (по существующему `id` либо по уникальной связке `(title документа, сущность фикстуры)` через `fixture.Documents` и `ListDocuments`); переписываются `id`, `entity_id` (на текущий `EntityID` документа, если старый ID отсутствует в сеансе или перепривязка нелокальная) и путь `.tasking/documents/<текущий ID>.md` с сериализацией `storage.MarshalDocument`. При неоднозначности или ошибке сериализации исходный `action` не меняется.

    Тесты (все новые прошли):
    - `internal/tui/ux_storage_rebind_test.go`:
      - `TestUXStorageWriteRebindsStaleEntityIDsAcrossSessions` — две реальные `StartUXDriver`-сессии с разными ULID: запись со старым путём/`id`/`parent`/`depends_on`/`related_to` обновляет сущность сессии 2 (`CompletedAt`, `Result`), `parent` равен текущему родителю, `depends_on` и `related_to` содержат текущие ULID без старых, файл со старым ULID НЕ создан, количество сущностей в сервисе и `.md`-файлов в `.tasking/entities` не изменилось (сирот нет).
      - `TestUXStorageWriteRebindsDocumentAcrossSessions` — аналогичная сквозная проверка документа фикстуры: старый файл документа не появляется, текущий документ получает новое содержимое, `EntityID` указывает на сущность сессии 2, число файлов не меняется.
      - `TestUXStorageWriteLocalVerbatimAndCorruptPassthrough` — локальная запись с комментарием в YAML записывается байт-в-байт без пересериализации; повреждённый YAML пишется побайтово по исходному пути.
      - `TestUXReplayReportRebindsStorageWriteEndToEnd` — полный цикл `ux.SessionManager` → `BuildReport` → `ux.Store.Save` → `ux.ReplayReport` на двух сессиях с разными ULID: `goal_achieved=true`, все критерии `same` и achieved, число сущностей в снимках совпадает, строки дерева `Blocking subtask` (завершена) и `Dependent task` (разблокирована) в снимке после `storage_write` у реплея в точности совпадают с эталонной сессией.
      - `TestUXStorageWriteAmbiguousAndExtraStaleIDs` — неоднозначный заголовок даёт откат к исходному action, лишние несопоставимые старые ID отбрасываются при сохранении текущих.

    Документация: `docs/mcp-server.md` (описание `storage_write` и `tasking_ux_replay`) и продуктовый план `DOC-01MAC8TJ9VF5KXW9BJE899823Z` дополнены правилами перепривязки. `tasking_validate` valid=true.

    Проверки: gofmt, go vet ./..., go test ./..., go test -race ./... (rc=0), go build ., coverage 86.2% (порог 60%) прошли.

    Проверка на MCP с нестейлым сервером (`server_stale=false`, commit 8c01a70; бинарники `/home/alexript/go/bin/tasking` и `/home/alexript/bin/tasking` пересобраны, прежний MCP-процесс остановлен):
    - `tasking_ux_replay` baseline `ready-work-empty-refresh` (`source_report_id=RPT-01MB3NFMHVW9N8NB52R4ZTWV20`) → отчёт `RPT-01MB4F272YA2842GTS7ZQ286J6`: `goal_achieved=true` (при `source_goal_achieved=true`), все 6 критериев `same=true` и achieved (bad=[]), `end_reason=finished`.
    - `tasking_ux_compare` против `RPT-01MB3NFMHVW9N8NB52R4ZTWV20`: `regressed=[]`, `new=[]`, `rule_findings=0`, `delta.goal_changed=false`. Перезапись baseline не потребовалась.
    - Контрольный прогон всех 21 baselines в репозитории: 21/21 имеют `goal_achieved=true`, `source_goal_achieved=true`, пустые `bad` и `ux_compare` без regressed/new.
created_at: 2026-12-30T14:27:06.515785692Z
updated_at: 2026-12-30T21:53:54.82592269Z
completed_at: 2026-12-30T21:53:54.82592269Z
reopened_at: null
deleted_at: null
---

## Наблюдаемое поведение (2026-12-30, задача TSK-01MB0JJDXG875MG2X00JSRDJR4)

Сценарии UX, использующие шаг `storage_write` для внешнего изменения сущности фикстуры (например `ready-work-empty-refresh`, шаг внешнего завершения подзадачи `Blocking subtask`), невоспроизводимы через `tasking_ux_replay`: на свежей UX-сессии фикстура получает новые ULID сущностей и родителя, а `storage_write` хранит в записи буквальный путь и front matter с ULID из сессии записи.

Воспроизведение на актуальном коде (MCP сервер `server_stale=false`, commit `036637a`):
1. Свежий ИНТЕРАКТИВНЫЙ прогон `ready-work-empty-refresh` (persona newcomer, en-US, 120×40) полностью прошёл: отчёт `RPT-01MB3NFMHVW9N8NB52R4ZTWV20`, `goal_achieved=true`, `end_reason=finished`, `scenario_version=2`, все 6 критериев achieved=true, `failed_criteria=0`. Шаг `storage_write` был записан с `path: ".tasking/entities/SUB-01MB3NFMH77GW4M9GN6XPBE9TE.md"` и `id`/`parent` текущей сессии записи. Baseline `ready-work-empty-refresh` перезаписан этим отчётом через `tasking_ux_save_baseline`.
2. `tasking_ux_replay` этого свежего baseline → отчёт `RPT-01MB3NGDC2YVK9NZC5GRRG0HVQ`: `goal_achieved=false` (при `source_goal_achieved=true`), 2 критерия из 6 дивергируют (`same=false`): `work_appears_after_unblock` (baseline=true, replay=false) и `enter_opens_unblocked_work` (baseline=true «Dependent task», replay=false — на главном экране выбран незавершённый `Blocking subtask`). `tasking_ux_compare` baseline vs replay: `regressed=[]`, `new=[]`, `rule_findings=0`, но `delta.goal_changed=true` (`baseline.goal_achieved=true`, `current.goal_achieved=false`).
3. Прежний baseline (`RPT-01MAT4ZKM7MF43PWGPVKMB0KJK` от 27.12) имел ту же проблему с путём `SUB-01MAT4ZKKJRBS6DBMT03M1TYP1.md` и старым `parent: TSK-01MAT4ZKKHPHFE2RZTWZFQ0VFY` — дело не в конкретной записи, а в механике.

Что физически происходит при replay: `writeStorage` записывает второй файл `<старый ULID>.md` с `<старым parent ULID>` внутрь нового изолированного проекта. Исходная подзадача фикстуры остаётся незавершённой, блокировка `Dependent task` не снимается; дополнительно в проекте появляется сиротская сущность (лишний `.md` в `.tasking/entities`), а критерий `state_min_entities: 8` её пропускает, потому что проверяет минимум `>=8`, а не точное число.

## Причина (проверена по коду)

- `internal/ux/replay.go` `rebindRecordedAction` перепривязывает только `action.Click`; `action.StorageWrite` проходит без изменений.
- `internal/tui/ux_driver.go:285-301` `writeStorage` пишет `filepath.Join(d.App.Service.Root(), filepath.FromSlash(action.Path))` дословно и не переписывает `id`/`parent` (и потенциально `depends_on`) во front matter записанного Markdown.

## Что сделать (направление, решить при выполнении)

При выполнении `storage_write` на replay (либо общий путь в `UXDriver.writeStorage` — решить и зафиксировать):
- Разобрать front matter записанного `Content` (`id`, `kind`, `title`, `parent`, `depends_on` и др. ссылочные ID). Если целевая сущность `action.Path` не существует в текущем проекте сессии (или её `id` не совпадает с ID текущей сущности в сессии), найти соответствующую сущность текущей фикстуры — например по паре `(kind, title)` из `Content` или через явный маппинг логических ключей фикстуры — и заменить целевой путь на `<текущий ID>.md`.
- Переписать `id` во front matter на ID текущей сущности, `parent` — на актуальный `ParentID` этой сущности в текущей сессии, а также ссылки `depends_on` (если записанные ID ссылаются на сущности фикстуры с теми же title/kind — переписать по маппингу; неизвестные/внешние ID оставить или обработать по зафиксированному правилу). Существующий валидный путь внутри текущей сессии (интерактивная запись) должен работать без изменений.

## Проверки

- Юнит/интеграционный тест replay с `storage_write`: записано на фикстуре с ID A и parent P1, replay на фикстуре с ID B и parent P2 обновляет именно файл B с корректным `parent: P2` и содержимым завершения, НЕ создаёт файл A, число сущностей в проекте не меняется.
- На нестейлом MCP после перезапуска: `tasking_ux_replay` baseline `ready-work-empty-refresh` (`RPT-01MB3NFMHVW9N8NB52R4ZTWV20`) даёт `goal_achieved=true`, все 6 критериев `same=true`; `tasking_ux_compare` против baseline не показывает `goal_changed` и новых/регрессированных находок.
- Стандартные: gofmt, go test ./..., go test -race ./..., go vet ./..., go build .
