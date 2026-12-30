---
schema: 1
id: BUG-01MB40FKJRE872NZH0VEKZYDYV
kind: bug
title: Интерактивный ux_finish принимает goal_achieved=true при failed критериях, а ux_replay вычисляет goal по критериям
priority: 40
parent: TSK-01MB0V3HX253NQXB0NM7VRA72F
result: |-
    Исправлено вычислением `goal_achieved` из критериев в единой точке сборки отчёта, так что интерактивное завершение и replay одного маршрута используют одну формулу. Коммит кода, тестов и документации: `2413a93` (`fix(ux): compute goal_achieved from criteria on interactive finish`).

    Выбранный вариант решения: `goal_achieved` из входа `tasking_ux_finish` трактуется только как заявление агента; отчёт сохраняется с фактически вычисленным флагом (сессия не теряется и повторный finish по-прежнему идемпотентно возвращает тот же отчёт), а при расхождении заявки с вычисленным результатом вызывающему явно возвращается `warning`. Это зафиксировано в продуктовом плане и схеме инструмента.

    Что изменено:
    1. `internal/ux/report.go`: `BuildReport(session, summary)` больше не принимает внешний `goalAchieved`; вычисляет `report.Criteria = EvaluateCriteria(...)` и ставит `report.GoalAchieved = CriteriaGoalAchieved(report.Criteria)` — новая экспортируемая функция `CriteriaGoalAchieved` возвращает `true` только для непустого набора критериев, где все `achieved=true` (прежняя формула `ux/replay.go`).
    2. `internal/ux/replay.go`: убрано отдельное раннее вычисление `goalAchieved` до `manager.Finish` — replay теперь вызывает тот же `BuildReport(finished, ...)`, то есть оба пути считают и критерии, и `goal_achieved` абсолютно одинаково по одним и тем же `session.Final` и `session.Steps`.
    3. `internal/mcpserver/ux_tools.go`:
       - `tasking_ux_finish` строит отчёт через `ux.BuildReport(session, input.Summary)`, сохраняет его и возвращает `GoalAchieved` отчёта.
       - В `UXFinishOutput` добавлено поле `warning,omitempty`: заполняется, когда `input.GoalAchieved != report.GoalAchieved`, с текстом о расхождении заявки и вычисленного результата и числом failed критериев.
       - У поля `UXFinishInput.GoalAchieved` добавлен `jsonschema:` description с объяснением computed-семантики; обновлён `Description` инструмента `tasking_ux_finish`.
    4. Другие вызовы `BuildReport` приведены к новой сигнатуре (`internal/tui/persona_form.go`, `internal/tui/scenario_smoke.go`, тесты `internal/mcpserver/session_test.go`, `internal/tui/ux_replay_determinism_test.go`): smoke-отчёты TUI теперь тоже получают честный вычисленный `GoalAchieved` вместо жёсткого `false`.
    5. Надёжность `source_goal_achieved` в baseline: новые baseline могут быть сохранены только из отчёта с вычисленным `goal_achieved=true` и проверяются дополнительно сервисной политикой `save_baseline` из закрытого `BUG-01MB40FK2KH0WSXKYFD9MH79QQ` (`commit b76980e`), которая отклоняет `goal=false` и любой failed критерий.
    6. Документация: `docs/mcp-server.md` (абзац `tasking_ux_finish`), `.agents/skills/ux-researcher/SKILL.md` (шаг finish и проверка `goal_achieved`/`failed_criteria`/`warning`), продуктовый план `DOC-01MAC8TJ9VF5KXW9BJE899823Z` через `tasking_document_update` (серверный коммит `898128d`).

    Тесты:
    - `internal/ux/report_goal_test.go`: `CriteriaGoalAchieved` (nil/пустой/failed/все true) и `BuildReport` (при failed критерии `GoalAchieved=false`, при полном достижении `true`). Покрытие `BuildReport` и `CriteriaGoalAchieved` — 100%.
    - `internal/mcpserver/ux_finish_goal_test.go` (через реальный MCP-протокол `connectTestServer`):
      - сценарий с одним заведомо failed критерием + `ux_finish(goal_achieved: true)` → `goal_achieved=false` в ответе и сохранённом отчёте, `failed_criteria=1`, `warning` непустой; последующий `tasking_ux_replay` → `goal=false`, `source_goal=false`, флаги интерактива и replay совпадают;
      - проходящий сценарий + `ux_finish(goal_achieved: false)` (under-claim) → вычисленный `goal_achieved=true` и `warning`; `tasking_ux_replay` → `goal=true`, `source_goal=true`, все критерии `same`/`current_achieved`, флаг совпадает с интерактивным.

    Стандартные проверки: `gofmt`, `go test ./...`, `go test -race ./...` (`EXIT=0`), `go vet ./...`, `go build .` — все зелёные; покрытие 86.1% (`scripts/check-coverage.sh` пройден); временные файлы удалены. Бинарники `/home/alexript/go/bin/tasking` и `/home/alexript/bin/tasking` пересобраны, MCP-сервер перезапущен.
created_at: 2026-12-30T17:38:04.504742135Z
updated_at: 2026-12-30T18:29:03.062277472Z
completed_at: 2026-12-30T18:29:03.062277472Z
reopened_at: null
deleted_at: null
---

## Наблюдаемое поведение (форензика 2026-12-30)

Семантика поля `goal_achieved` различается между интерактивным завершением UX-сессии и replay одного и того же маршрута:

1. Интерактивный `tasking_ux_finish` принимает параметр `goal_achieved` от вызывающего и записывает его в отчёт как есть — без проверки, что все success criteria реально достигнуты (либо `EvaluateCriteria` при finish вызывается отдельно и флаг не согласуется с ней). Пример в локальном store:
   - `RPT-01MAPQ0V58RCARF74BXQH7PGY7` (`move-entity`, `replay_of=null`): в `report.json` поле `goal_achieved: true`, но в `report.criteria` три критерия имеют `achieved: false` (`task_moved`, `subtask_moved`, `bug_moved` — `actual` = BUG-ID выбранного узла). Baseline из этого отчёта получил `source_goal_achieved=true`.
2. `ux.ReplayReportWithProgress` (`internal/ux/replay.go:112-116`) вычисляет `goalAchieved` строго как конъюнкцию `criterion.Achieved` — поэтому replay отчёта, сохранённого с `goal_achieved=true` от агента, получает `goal_achieved=false` при `source_goal_achieved=true` (см. также аналогичное описание в закрытом `BUG-01MAPJ912BP5M7QQ4JWB09T27S`, где симптом частично проявлялся на снятых evidence). А `CompareReplayCriteria` ставит `same=true` при совпадении fail↔fail.

## Влияние

Поле `source_goal_achieved` в baseline не является надёжным доказательством, что все критерии эталона проходили: агент может завершить сессию с `goal_achieved=true` при невыполненных критериях, получить «успешный» baseline по `source_goal_achieved`, а последующий replay покажет расхождение или молчаливый `fail→fail` (`same=true`).

## Предлагаемое решение

- В `Finish` UX-сессии (общий service / `SessionManager.Finish` либо обработчик MCP `tasking_ux_finish`) вычислять критерии через `EvaluateCriteria` и приводить `goal_achieved` к фактическому результату (`goal_achieved` из входа трактовать только как заявление агента — либо заполнять вычисленным, либо отклонять вызов/возвращать предупреждение при расхождении заявленного `true` с failed критериями). Зафиксировать выбор в продуктовом плане и схеме инструмента (описание поля `goal_achieved` в input `tasking_ux_finish`).
- Сделать `source_goal_achieved` в baseline надёжно означающим «все критерии achieved» (или отдельно хранить вычисленный флаг и учитывать его в `save_baseline` — см. связанный баг про сохранение failed baselines).
- Тесты: `ux_finish` с `goal_achieved=true` при одном намеренно failed критерии не даёт отчёт с `goal_achieved=true` (или явно сигнализирует ошибку); интерактивное завершение и replay одного прошедшего маршрута дают одинаковый `goal_achieved`.
