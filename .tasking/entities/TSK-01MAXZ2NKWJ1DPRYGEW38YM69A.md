---
schema: 1
id: TSK-01MAXZ2NKWJ1DPRYGEW38YM69A
kind: task
title: Показывать резолюцию закрытия сущности в TUI
priority: 30
parent: STO-01MA01WBBSR8NP2KKPSRG7X5X3
created_at: 2026-12-28T09:18:05.436468567Z
updated_at: 2026-12-28T13:34:16.899402669Z
completed_at: 2026-12-28T13:34:16.899402669Z
reopened_at: null
deleted_at: null
---

## Текущее поведение

Резолюция закрытия сущности (поле `result`, front matter `result`) записывается при выполнении (`tasking_complete` обязателен для subtask/bug, есть в CLI/MCP), но в TUI никак не отображается:

- Панель Details (`App.Select`, internal/tui/app.go:424-444) рендерит Title, ID, Kind, Priority, State, ReopenedAt и Description — поля `Result` и `CompletedAt` не выводятся вовсе.
- Резолюция видна только внутри формы редактирования (internal/tui/forms.go:152, поле «Result:»), то есть чтобы посмотреть, чем закрыли задачу, нужно открыть её на редактирование.
- Открытие (reopened_at) при этом показывается — асимметрия заметная.

## Требуемое поведение

- В панели Details при непустом `entity.Result` показывать резолюцию закрытия, независимо от kind (Result есть у всех сущностей в домене) и от текущего состояния (result сохраняется после reopen) — критерий «поле непустое», не состояние.
- Рядом со строкой ReopenedAt показывать дату закрытия `CompletedAt` (для выполненных сущностей).
- Размещение и стиль — как у остальных строк панели (label Muted через semanticText); результат рендерить тем же `renderMarkdown`, что и Description (резолюции пишутся в Markdown, часто многострочные). Решения о макете зафиксировать в result задачи.
- Второй рендер деталей (internal/tui/groups.go:183 — детали групп) резолюции не касается, но убедиться, что унификация не потребуется; дерево, поиск, ready-work не расширять — резолюция только в Details.

## Реализация

1. Новая строка локализации `tui.completed_at` через `localetl add` во все локали (по образу `tui.reopened_at`); `tui.result` уже существует («Result: ») — переиспользовать или завести отдельный ключ для заголовка блока резолюции, решение зафиксировать. После изменения — `localetl validate`.
2. Тесты SimulationScreen (120×40 и 80×24): done-сущность с result — Details показывает дату закрытия и резолюцию; открытая сущность — не показывает; done без result — показывает только дату закрытия; reopen после completion — reopen-строка и сохранённый result.
3. По правилам AGENTS.md наблюдаемый вид меняется: обновить затронутые *.tape/GIF (сценарии, показывающие детали сущностей — например, entity-lifecycle, find-and-edit-task) и затронутые UX-сценарии/baselines из свежих finished-прогонов; ссылки в README/docs проверить.
4. При необходимости дополнить соответствующую главу docs (описание панели Details).

## Ограничения

- Домен, storage и семантика completion/reopen не меняются; `result` остаётся редактируемым в форме.
- Изменения локализованы в internal/tui (+ l10n, docs, записи).

## Проверки

- gofmt, `go test ./...`, `go test -race ./...`, `go vet ./...`, `go build .`, coverage-скрипт.
- `localetl validate` зелёный.
- Обновлённые baselines проходят replay без ошибок.
