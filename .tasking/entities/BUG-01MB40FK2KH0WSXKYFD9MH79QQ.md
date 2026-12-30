---
schema: 1
id: BUG-01MB40FK2KH0WSXKYFD9MH79QQ
kind: bug
title: tasking_ux_save_baseline сохраняет baseline из goal=false и replay-отчётов, перезаписывая хороший эталон цепочками replay-of-replay
priority: 40
parent: TSK-01MB0V3HX253NQXB0NM7VRA72F
created_at: 2026-12-30T17:38:03.987773419Z
updated_at: 2026-12-30T17:38:03.987773419Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Наблюдаемое поведение (форензика при выполнении `TSK-01MB12XTQVZ7E9VKVX0SX0C1JN`, 2026-12-30)

`tasking_ux_save_baseline` (`Service.SaveUXBaseline`/`CreateUXBaseline`/`UpdateUXBaseline` в `internal/service/ux.go` — в файле нет ни одной проверки `GoalAchieved`) сохраняет baseline из любого отчёта, включая:
1. отчёты с `goal_achieved=false` (и даже отчёты, где критерии failed), которые затем становятся эталоном baseline и при повторном replay воспроизводят `fail→fail` как `same=true` / `compare` без `regressed` — нарушая инвариант «baseline = успешный эталон»;
2. отчёты, которые сами являются результатом `tasking_ux_replay` (`replay_of_report_id != null`). Такие отчёты имеют уже перепривязанные координаты кликов и `replay_of` цепочки. При сохранении их в baseline и повторном replay/rebind-цикле действия размываются от поколения к поколению.

Реальные примеры в git-истории `.tasking/ux/baselines`:
- `delete-confirm-cancel.json`: baseline перезаписывался цепочкой replay-отчётов `RPT-01MAPMFB...` (interactive, goal=false) → replay `RPT-01MARYWN...` → replay `RPT-01MB3M771...` → baseline `source_report_id = RPT-01MB3QBHH...` (`replay_of: RPT-01MB3M771...`), все версии `goal_achieved=false`, критерий `neighbor_selected_after_delete` падает.
- `move-entity.json`: единственный хороший интерактивный прогон `RPT-01MAPQ0V...` в истории был позже перезаписан цепочкой из 6+ replay-отчётов, все `goal=false`.
- В текущем дереве `.tasking/ux/baselines` четыре файла с `report.goal_achieved=false` (`delete-confirm-cancel`, `find-and-edit-task`, `move-entity`, `trash-restore`).

## Влияние

Операция «обновить baseline через replay» при механическом вызове `tasking_ux_save_baseline` на результате `tasking_ux_replay` (типичный паттерн автоматизации) ухудшает и размывает baseline вместо обновления эталона, причём `compare`/`replay` продолжают показывать зелёное сравнение fail→fail. Пользователь/агент теряет прежний рабочий эталон и получает ложное ощущение успешного обновления.

## Предлагаемое решение

- В `Service.SaveUXBaseline`/`CreateUXBaseline`/`UpdateUXBaseline` (или в слое `mcpserver` перед вызовом — лучше в общем service, чтобы CLI/MCP/TUI проходили одинаково) отклонять сохранение baseline из отчёта с `goal_achieved=false` по умолчанию с явной ошибкой (например, structured `invalid_argument` с указанием failed критериев).
- Для отчётов с `replay_of_report_id != ""` — либо по умолчанию отклонять сохранение replay-отчёта как источника нового baseline (рекомендуя fresh finished run / исходный интерактивный прогон), либо разрешать только через явный opt-in флаг (например `allow_replay_report=true`), с документацией риска накопления перепривязанных координат. Отдельно рассмотреть защиту от перезаписи существующего успешного baseline отчётом с худшим набором failed критериев.
- Тесты: service/MCP тесты на отказ `goal=false`, на политику replay-отчётов, на сохранение валидного fresh finished run с `goal=true`.
