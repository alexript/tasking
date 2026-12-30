---
schema: 1
id: BUG-01MB40FKJRE872NZH0VEKZYDYV
kind: bug
title: Интерактивный ux_finish принимает goal_achieved=true при failed критериях, а ux_replay вычисляет goal по критериям
priority: 40
parent: TSK-01MB0V3HX253NQXB0NM7VRA72F
created_at: 2026-12-30T17:38:04.504742135Z
updated_at: 2026-12-30T17:38:04.504742135Z
completed_at: null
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
