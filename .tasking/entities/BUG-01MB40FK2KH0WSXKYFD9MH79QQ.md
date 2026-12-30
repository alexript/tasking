---
schema: 1
id: BUG-01MB40FK2KH0WSXKYFD9MH79QQ
kind: bug
title: tasking_ux_save_baseline сохраняет baseline из goal=false и replay-отчётов, перезаписывая хороший эталон цепочками replay-of-replay
priority: 40
parent: TSK-01MB0V3HX253NQXB0NM7VRA72F
result: |-
    Исправлено в общем сервисном слое, поэтому правила одинаково действуют для MCP, TUI и любых других вызовов сервиса. Коммит кода и документации: `b76980e` (`fix(ux): require passing non-replay source for UX baselines`).

    Что сделано:
    1. `internal/service/ux.go`:
       - Общая функция политики `validateUXBaselineReportPolicy(report, allowReplay)` и единая точка `validateUXBaselineSource(report, allowReplay)`:
         - отклоняет незавершённые сессии (`end_reason != "finished"`) через `UXReportUnfinishedError` (теперь и `SaveUXBaseline`, которая раньше вообще не вызывала `validateUXBaselineSource` и принимала любые отчёты);
         - отклоняет отчёты с `goal_achieved=false` ИЛИ с любым критерием `achieved=false` (защита и от флага `true` при failed критериях) через типизированный `UXBaselineGoalError` с полями `ReportID`, `GoalAchieved`, `FailedCriteria`; ошибка перечисляет ID failed критериев и рекомендует свежий успешный прогон;
         - отклоняет отчёты с `replay_of_report_id != ""` по умолчанию через `UXBaselineReplayReportError` с явным указанием `allow_replay_report=true` и риска накопления перепривязанных координат; opt-in реализован функциональной опцией `AllowUXBaselineReplayReport()`.
       - Политика применяется во всех четырёх операциях: `SaveUXBaseline` (MCP), `CreateUXBaseline` и `UpdateUXBaseline`/`PreviewUXBaselineUpdate` (TUI). Проверка выполняется ДО записи файлов и коммита, поэтому отклонённое обновление никогда не перезаписывает существующий эталон. Для `goal=false` opt-in не предусмотрен (инвариант «baseline = успешный эталон»).
    2. MCP (`internal/mcpserver/ux_baseline.go`, `errors.go`):
       - В `tasking_ux_save_baseline` добавлено поле `allow_replay_report` (`allow_replay_report=true` передаёт `service.AllowUXBaselineReplayReport()`); описание инструмента обновлено.
       - `classifyError` возвращает структурированный `code: "invalid_argument"` с заполненными `report_id` и подсказкой `action` как для goal-отказа, так и для replay-отказа (проверено на уровне реального stdio MCP-протокола).
    3. TUI (`internal/tui/ux_baseline_save.go`, локали): новые ошибки отображаются локализованными строками `error.ux_report_goal_not_achieved` и `error.ux_report_replay_source` в статусе и предпросмотре diff обновления; оба ключа добавлены через `localetl` во все 9 локалей, `localetl validate` → `OK: 9 locales, 889 keys each`.
    4. Документация: обновлены раздел `tasking_ux_save_baseline` в `docs/mcp-server.md` (правила, `allow_replay_report`, риск дрейфа координат, связь с `allow_stale_server`) и продуктовый план `DOC-01MAC8TJ9VF5KXW9BJE899823Z` через `tasking_document_update` (серверный коммит `8b6dcdf`).
    5. Тесты:
       - Новые `internal/service/ux_baseline_policy_test.go` (отказ goal=false, отказ goal=true с failed критерием, отказ unfinished для `SaveUXBaseline`, отказ replay по умолчанию во всех операциях, неизменность существующего baseline при отказе, успешный opt-in для replay и сохранение/обновление из валидного свежего отчёта) и `internal/mcpserver/ux_baseline_policy_test.go` (структурированные `invalid_argument` с `report_id`/`action`/`message` по MCP и opt-in флаг).
       - TUI: тест маппинга локализованных ошибок `internal/tui/ux_baseline_save_error_test.go`, дополнительно в существующем экране проверяется показ причины политики в предпросмотре для непроходящего отчёта. Тестовый хелпер `seedUXBaseline` для viewer/compare/replay тестов пишет исторические failing-фикстуры напрямую через `ux.BaselineStore.Save` без ослабления сервисной политики; в stdio e2e проверяется и отказ replay без флага, и успех с `allow_replay_report: true`.
       - Покрытие новых функций: `AllowUXBaselineReplayReport` 100%, `uxBaselinePolicy` 100%, `validateUXBaselineReportPolicy` 100%.

    Проверки: `gofmt`, `go test ./...`, `go test -race ./...`, `go vet ./...`, `go build .` — все зелёные; покрытие 86.1% (порог 60% пройден `scripts/check-coverage.sh`); `tasking_validate` → `valid: true`; временные артефакты (`coverage.out`, `./tasking`) удалены. После коммита бинарники `/home/alexript/go/bin/tasking` и `/home/alexript/bin/tasking` пересобраны, MCP-сервер перезапущен (`server_stale=false`).
created_at: 2026-12-30T17:38:03.987773419Z
updated_at: 2026-12-30T18:16:43.46441463Z
completed_at: 2026-12-30T18:16:15.59466046Z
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
