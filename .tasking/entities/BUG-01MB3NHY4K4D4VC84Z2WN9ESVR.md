---
schema: 1
id: BUG-01MB3NHY4K4D4VC84Z2WN9ESVR
kind: bug
title: 'Replay storage_write пишет по старому ULID-пути и parent: создаёт сиротский файл вместо изменения фикстуры'
priority: 60
parent: TSK-01MB0V3HX253NQXB0NM7VRA72F
related_to:
    - TSK-01MB0JJDXG875MG2X00JSRDJR4
created_at: 2026-12-30T14:27:06.515785692Z
updated_at: 2026-12-30T14:27:28.057457169Z
completed_at: null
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
