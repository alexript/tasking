---
schema: 1
id: TSK-01MB0JJDXG875MG2X00JSRDJR4
kind: task
title: Перезаписать устаревший baseline ready-work-empty-refresh
priority: 40
parent: STO-01MAP2PKZFNPBYYS74VSK9Q2MV
result: |-
    Baseline `ready-work-empty-refresh` перезаписан из свежего интерактивного finished-прогона на нестейлом сервере (коммит сервера `1597a4f`, авто-коммит `.tasking/ux`).

    ## Прогон и сохранение baseline
    1. `tasking_server_info` перед прогонами: `server_stale=false` (server_commit `036637a`, отличается от git HEAD только коммитами `.tasking/`). Пересборка сервера не потребовалась.
    2. Интерактивный прогон сценария `ready-work-empty-refresh` (persona `newcomer`, locale `en-US`, 120×40) через `tasking_ux_start` → 8 действий `tasking_ux_action` → `tasking_ux_finish`:
       - Отчёт `RPT-01MB3NFMHVW9N8NB52R4ZTWV20`, `goal_achieved=true`, `end_reason=finished`, `scenario_version=2` (совпадает с версией прежнего baseline — критерии и версия сценария НЕ менялись, поэтому шаг «согласовать версии критериев» не потребовался).
       - Все 6 критериев achieved=true, `failed_criteria=0`, `findings=0`, 8 шагов:
         - `r` открыл `ready`, в таблице `Blocking subtask` (`SUB-01MB3NFMH77GW4M9GN6XPBE9TE`), исключённые сущности в список не попадают; футер новый `Tab/Backtab switch focus · Enter open · Esc close`.
         - Внешнее завершение `Blocking subtask` выполнено через `tasking_ux_action` `storage_write` с актуальным путём и `result`/`completed_at` этого прогона; повторное открытие `r` показало `Dependent task` в списке ready и отсутствие `Blocking subtask`.
         - `Enter` открыл `Dependent task` в главном дереве (`main.details` показывает `Dependent task` и его TSK ID).
         - `x` завершил `Dependent task` в UI; повторный `r` показал пустой экран с текстом `No ready work candidates.` (и Details `No ready work candidates`).
         - `Esc` вернул на главное дерево: `page=main`, `focus_control_id=main.entities`, `state.entity_count=8` (ровно 8 `.md` файлов сущностей на диске — никаких лишних записей).
       - Сохранено в baseline: `tasking_ux_save_baseline(report_id=RPT-01MB3NFMHVW9N8NB52R4ZTWV20, name="ready-work-empty-refresh")` → `server_stale=false`, `source_report_id=RPT-01MB3NFMHVW9N8NB52R4ZTWV20`.

    ## Проверка tasking_ux_replay / tasking_ux_compare
    - `tasking_ux_replay("ready-work-empty-refresh")` нового baseline → отчёт `RPT-01MB3NGDC2YVK9NZC5GRRG0HVQ` (`server_stale=false`).
    - `tasking_ux_compare(baseline_report_id="ready-work-empty-refresh", current_report_id="RPT-01MB3NGDC2YVK9NZC5GRRG0HVQ")`:
      - `regressed=[]`, `new=[]`, `fixed=[]`, `incompatibilities=[]`, `rule_findings=0/0`, `deadlocks=0/0`, метрики steps/returns совпадают (8 и 2);
      - единственное различие — `delta.goal_changed=true` (`baseline.goal_achieved=true`, `current.goal_achieved=false`), а по критериям replay `same=false` у `work_appears_after_unblock` и `enter_opens_unblocked_work`.
    - Причина этой дивергенции — НЕ интерфейс и НЕ критерии сценария, а дефект самого replay для шага `storage_write`: `writeStorage` (`internal/tui/ux_driver.go:285`) пишет по буквальному пути `action.Path` с ULID из сессии записи (`SUB-01MB3NFMH77...md`) и со старым `parent` во front matter. В replay-сессии с новыми ULID фикстуры этот шаг создаёт второй сиротский `.md` файл вместо изменения сущности фикстуры, поэтому `Blocking subtask` остаётся незавершённой (критерий `state_min_entities: 8` при этом молча пропускает 9-ю сущность). У старого baseline была та же проблема с путём `SUB-01MAT4...md`.
    - Затруднение с Tasking сразу зафиксировано в Tasking согласно правилу: создан и связан через related с этой задачей баг **BUG-01MB3NHY4K4D4VC84Z2WN9ESVR** (priority 60, под активной задачей UX replay `TSK-01MB0V3HX253NQXB0NM7VRA72F`, чтобы не блокировать завершение текущей задачи) — «Replay storage_write пишет по старому ULID-пути и parent: создаёт сиротский файл вместо изменения фикстуры» с точным воспроизведением, указанием мест в коде и проверкой на `ready-work-empty-refresh`. После его исправления replay/compare этого нового baseline должны проходить полностью без `goal_changed`.

    Стандартные проверки кода не требовались по описанию задачи (изменены только ресурсы `.tasking/ux/baselines`, их коммитит сервер). Рабочее дерево git чистое (`git status` без изменений).
created_at: 2026-12-29T09:37:13.648410216Z
updated_at: 2026-12-30T14:27:28.961899983Z
completed_at: 2026-12-30T14:27:28.961899983Z
reopened_at: null
deleted_at: null
---

Baseline .tasking/ux/baselines/ready-work-empty-refresh записан 2026-12-27 (коммит 4d52bfc) и не переизаписывался после изменения наблюдаемого вида ReadyScreen: 585c335 добавил Tab/Backtab-фокус, клавиатурную прокрутку Details и вертикальные скроллбары обеих панелей (настройка scrollbars), а затем — футер «Enter open · Tab focus · Esc close» (ключ tui.ready_footer, задача TSK-01MAY0N7C36QTZD9H4JYAX4KZ6). Baseline ready-work-ranking уже обновлён (RPT-01MB0J2NYRGFW0KEF66Z7R3X07); empty-refresh остался со старым снимком, и его replay/compare будет давать ложные расхождения.

## Требуемое

- Прогнать сценарий ready-work-empty-refresh (persona newcomer, locale en-US, 120×40) на актуальном бинарнике, завершить с tasking_ux_finish (goal_achieved) и перезаписать baseline через tasking_ux_save_baseline; проверить tasking_ux_replay/tasking_ux_compare без регрессий.
- Перед прогоном проверить tasking_server_info на server_stale (пересобрать/перезапустить MCP-процесс при необходимости).
- Если сравнение вскроет изменения в критериях сценария — согласовать их версии отдельным шагом.

## Проверки

- replay/compare против нового baseline без regressed/new.
- Стандартные проверки не требуются (изменение только .tasking/ux ресурсов, коммитит сервер).

## Влияние

Низкое-среднее: устаревший baseline превращает compare в источник ложных diff для одного из двух ready-сценариев.
