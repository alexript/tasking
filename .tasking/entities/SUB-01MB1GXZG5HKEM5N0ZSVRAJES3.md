---
schema: 1
id: SUB-01MB1GXZG5HKEM5N0ZSVRAJES3
kind: subtask
title: Обновить regression-plan-newcomer baseline и проверить смежные сценарии
priority: 60
parent: TSK-01MAY10R78ZFBDFHZZJAK0TZSN
depends_on:
    - SUB-01MB1GXZG5HKEM5N0ZSSTWH42F
result: |-
    Baseline `regression-plan-newcomer` обновлён до чистого интерактивного источника и проверен; все 10 смежных сценариев с coordinate clicks по формам прогнаны и сравнены. Изменения `.tasking` закоммичены серверным коммитом `3bd4242` (`tasking: ux.save_baseline 2 resources`), рабочее дерево чистое (`git status --short` пуст).

    1. Обновление baseline `regression-plan-newcomer` на свежем нестейлом MCP (`server_stale=false`, `server_commit=5d8edcc`):
    - Исходный `source_report_id` до правки: `RPT-01MAS7AR7WTKDDTS95VE04QYKW`.
    - Сначала проверен текущий `tasking_ux_replay("regression-plan-newcomer")` исходного baseline: маршрут из 59 шагов проходит с `goal_achieved=true`, всеми критериями достигнутыми.
    - Важное уточнение относительно формулировки «выполнить replay и сохранить baseline»: после того, как формулировка подзадачи была написана, мы закрыли баг `BUG-01MB40FK2KH0WSXKYFD9MH79QQ` (коммит `b76980e`) — `tasking_ux_save_baseline` теперь по умолчанию ОТКЛОНЯЕТ отчёты, у которых заполнен `replay_of_report_id`, требуя fresh finished источник (opt-in `allow_replay_report=true` сознательно не использовался, чтобы не сохранять отчёт replay). Поэтому вместо сохранения replay-отчёта выполнен новый чистый интерактивный прогон: проверенные replay-действия (59 шагов) выполнены в новой изолированной интерактивной сессии через `tasking_ux_start` → `tasking_ux_action` (клики по кнопкам с чистым `control_id` передаются с `control_id`, координатные клики — по точным перепривязанным координатам без `control_id`, чтобы не схлопывались в центр) → `tasking_ux_finish`. Получен чистый интерактивный отчёт:
      - `report.id = RPT-01MB4BZ4HY0VZD8EY0C976N5N2`, `replay_of_report_id` отсутствует (null), `end_reason="finished"`, `steps=59` (ровно 59 шагов, как у исходного маршрута — в пределах сценарного `max_steps`).
      - Вычисленный сервером `goal_achieved=true` (без предупреждения о расхождении заявки `warning`), все 8 из 8 критериев `achieved=true`.
      - Сохранён через `tasking_ux_save_baseline(name="regression-plan-newcomer", report_id=RPT-01MB4BZ4HY0VZD8EY0C976N5N2)` без `allow_stale_server` и без `allow_replay_report`. Проверены файлы на диске: `.tasking/ux/baselines/regression-plan-newcomer.json` содержит `source_report_id = RPT-01MB4BZ4HY0VZD8EY0C976N5N2`, `report.id = RPT-01MB4BZ4HY0VZD8EY0C976N5N2`, `report.goal_achieved = true`, `report.criteria` все `achieved: true`.
    - Проверка нового baseline replay/compare:
      - `tasking_ux_replay("regression-plan-newcomer")` на новом baseline → `RPT-01MB4BZ7TBMHRPQCT9Y37D4FSF`: `goal_achieved=true`, `source_goal_achieved=true`, 59 шагов, все критерии `same=true` и `current_achieved=true` (`bad=[]`), `server_stale=false`.
      - `tasking_ux_compare` (`baseline_report_id=RPT-01MB4BZ4HY0VZD8EY0C976N5N2`, `current_report_id=RPT-01MB4BZ7TBMHRPQCT9Y37D4FSF`): `regressed=[]`, `new=[]`, `incompatibilities=[]`, `delta.goal_changed=false`.

    2. Смежные сценарии с coordinate clicks по формам:
    Прогнаны все 10 сценариев из списка предыдущей подзадачи (сценарии с кликами по формам; сценарии с формами регрессий помимо `regression-plan-newcomer` в baselines не имеют отдельного открытого baseline — `regression-plan-experienced.yaml` без `.json` baseline). Для каждого выполнены `tasking_ux_replay` по имени baseline и `tasking_ux_compare` с его `source_report_id`. У всех 10 `goal_achieved=true`, `source_goal_achieved=true`, все критерии `same`/`current_achieved`, `regressed=[]`, `new=[]`, `incompatibilities=[]`:
    - `change-theme`: replay `RPT-01MB4BZAH5FHPC9S3632H6DM7B` (45 шагов)
    - `create-first-task`: replay `RPT-01MB4BZCZG6VFWYPQRRHDFY83K` (35 шагов)
    - `dependencies-edit`: replay `RPT-01MB4BZEW3AFYA134P584CV9J0` (52 шага)
    - `dependencies-validation`: replay `RPT-01MB4BZGZMFS5F9D7NNQY2GFF1` (53 шага)
    - `grouping-newcomer`: replay `RPT-01MB4BZK24H05S8QX6S4Z4JBZW` (26 шагов)
    - `move-entity`: replay `RPT-01MB4BZKWPP58JHPGWV9NQB9E0` (29 шагов)
    - `search-entity-filters`: replay `RPT-01MB4BZN82A5KVRZAG31XT6HX7` (56 шагов)
    - `search-fuzzy-unicode`: replay `RPT-01MB4BZV58RPX9JP25FM01Y2KT` (17 шагов)
    - `search-group-sort`: replay `RPT-01MB4BZZ36EMBG045RDBF643S4` (63 шага)
    - `settings-display`: replay `RPT-01MB4C02M4YFXM6QF1QE9RM7EM` (51 шаг)

    3. Стандартные проверки (явно выполнены на этом дереве; Go-код подзадачей не менялся):
    - `go vet ./...` — прошёл
    - `go test ./...` — прошёл (`go test ./... OK`)
    - `go test -race ./...` — прошёл (`go test -race ./... OK`)
    - `go build .` — прошёл (`./tasking` удалён)
    - Покрытие `go test -covermode=atomic -coverprofile=coverage.out ./...` + `scripts/check-coverage.sh` — пройдено (86.1% >= 60%), `coverage.out` удалён. `tasking_validate` → `valid: true`, `server_stale=false`.
created_at: 2026-12-29T18:27:49.3816227Z
updated_at: 2026-12-30T21:07:05.215150358Z
completed_at: 2026-12-30T21:07:05.215150358Z
reopened_at: null
deleted_at: null
---

На свежем нестейлом MCP выполнить replay с goal_achieved=true и всеми критериями, сохранить baseline через tasking_ux_save_baseline, сравнить результат. Прогнать остальные сценарии с coordinate clicks по формам без прежних exposed controls и стандартные test/vet/build/coverage проверки.

<!-- tasking-decompose:fingerprint=38c36ae6afd70b5edd65b8da12428444612eafe2656b389801c7675b562159c1:index=3 -->
