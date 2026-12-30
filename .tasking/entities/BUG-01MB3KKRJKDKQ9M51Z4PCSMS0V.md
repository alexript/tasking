---
schema: 1
id: BUG-01MB3KKRJKDKQ9M51Z4PCSMS0V
kind: bug
title: 'Replay ломает клики с control_id без координат: rebindRecordedAction превращает их в клик в (0,0)'
priority: 60
parent: TSK-01MB0V3HX253NQXB0NM7VRA72F
related_to:
    - BUG-01MB3NHY4K4D4VC84Z2WN9ESVR
    - SUB-01MAXZYD96Q9YG7542J2H76SW3
created_at: 2026-12-30T13:53:09.203329199Z
updated_at: 2026-12-30T14:27:28.464555777Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Наблюдаемое поведение (обнаружено 2026-12-30 при проверке UX-форм для SUB-01MAXZYD96Q9YG7542J2H76SW3)

Любой baseline, в котором агент записывал клики через `tasking_ux_action` с `click: {control_id: "..."}` БЕЗ явных x/y (в JSON шага сохраняется `{"click": {"control_id": "entity-form.save"}}` — поля X/Y нулевые и срезаны omitempty), падает при `tasking_ux_replay` на актуальном HEAD (11c9e0a, server_stale=false).

Контрольные прогоны (сервер свежий, server_stale=false):
- baseline `create-first-task` (`source_report_id=RPT-01MB12Q1Z5CC68J0DY874JY1H7`, `finished_at=2026-12-29T14:19:23Z`, goal=true, все 13 критериев true):
  - replay `RPT-01MB3KDXE2HJHZRVT9WHDRCD18` (одиночный последовательный запуск — не гонка): goal=false, 10 из 13 критериев расходятся с baseline (`invalid_priority_rejected`, `allowed_story_parent`, `allowed_bug_parent`, `task_in_tree` и др.).
  - Шаг 6: в baseline `before` и replay `before` снимки совпадают (`entity-form.priority` = `20abc`, `title` = `Hierarchy epic`, `page` = `entity-form`), и в baseline шаг 6 — `{"click": {"control_id": "entity-form.save"}}`. В replay записанное действие шага 6 становится `{"click": {}}`, клик уходит в точку `(0,0)` (левый верхний угол экрана), форма не сохраняется и не показывает `Error:`, все последующие шаги каскадно дивергируют.
  - Все клики этого baseline (`create-first-task`) хранят только `control_id` без координат (шаги 6, 18, 22, 26, 34).
- Аналогично расходится `find-and-edit-task` (baseline `RPT-01MB12QKJ8G596ZWWBBC1W2PD9`): replay `RPT-01MB3K47BJMQDN32GTC7HW2WXB` остаётся на `entity-form` после редактирования заголовка.

## Причина (проверена по коду и архивам отчётов)

Коммит `49e4ec5` (`feat(ux): expose regression plan and case form controls`) изменил `rebindRecordedAction` в `internal/ux/replay.go:136-194`:
- Раньше было: `if action.Click == nil || action.Click.ControlID != "" || recorded.Before == nil { return action }` — клики с `control_id` пропускались без перепривязки и исполнялись через `controlCenter` в `internal/tui/ux_input.go`.
- Теперь клики с `ControlID` тоже перепривязываются: `click.X = target.Bounds.X + click.X - previous.Bounds.X`, `click.Y = ...`, `click.ControlID = ""`.
- Для клика, записанного по `control_id` без координат, `click.X` и `click.Y` равны 0 (и не попадают внутрь `previous.Bounds` — формула относительного смещения подразумевает точку ВНУТРИ контрола). При неизменившихся `Bounds` получается `(0,0)` (или точка со смещением, вычисленным от нуля, а не от внутренней точки контрола), `ControlID` стирается, `injectClick` исполняет клик мимо цели.

Существующие тесты `internal/ux/replay_click_rebind_test.go` проверяют только клики с `ControlID`, у которых одновременно записаны ненулевые `X`/`Y` (`X: 12, Y: 27`), поэтому случай coordinate-less `control_id` не покрыт.

## Что сделать

В `rebindRecordedAction` (internal/ux/replay.go):
- Для клика с `ControlID != ""` перепривязку по относительному смещению делать только если записанная точка действительно задана и находится внутри `previous.Bounds` (или использовать явный признак наличия координат — проверить `ClickAction` и `Canonical()`, т.к. 0,0 может быть срезано). Иначе оставлять исходный `action` (с `ControlID`), чтобы `injectClick` кликнул в центр контрола через `controlCenter` (либо вычислять смещение от центра предыдущего контрола — выбрать и зафиксировать; сохранение `ControlID` проще и точнее соответствует исходному смыслу шага).
- Проверить также ветку `click.ControlID == ""` на `X=0, Y=0` (`ControlAtPoint` в (0,0) не должен случайно цеплять контрол рамки/фона).
- Учесть связь с BUG-01MB0V3W5CTEQ8QFYHW3WPY5RZ (поведение `injectClick` при координатном клике, когда ControlID стёрт).

## Проверки

- Юнит-тесты на `rebindRecordedAction` для клика `{ControlID: ..., X:0, Y:0}` (и с реальными Bounds контрола не в начале экрана): при неизменившемся layout клик попадает в тот же контрол; при сдвиге контрола — тоже.
- `tasking_ux_replay` baseline `create-first-task` (`RPT-01MB12Q1Z5CC68J0DY874JY1H7`) на нестейлом сервере: `goal_achieved=true` (как `source_goal_achieved=true`), критерии без расхождений с baseline; `find-and-edit-task` больше не застревает на `entity-form` из-за кликов по Save.
- Стандартные: gofmt, go test ./..., go test -race ./..., go vet ./..., go build .
