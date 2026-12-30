---
schema: 1
id: BUG-01MB3X015C945HG8AD5HNSTFF0
kind: bug
title: Список Candidates в редакторе зависимостей включает саму сущность и уже добавленные зависимости
priority: 50
parent: TSK-01MB0V3HX253NQXB0NM7VRA72F
created_at: 2026-12-30T16:37:08.396651881Z
updated_at: 2026-12-30T16:37:08.396651881Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Наблюдаемое поведение (обнаружено контрактным тестом подсказок `SUB-01MAXY63Z5YWZW53G2BA6RE088`, 2026-12-30)

В экране редактора зависимостей (`D`, страница `dependencies`) панель `Candidates` содержит **саму редактируемую сущность** и уже входящие в `DependsOn` зависимости. При этом при фокусе на `Candidates` подсказки (`ScreenBinding` `ActionDependenciesAdd`) показывают `a add` (`Available` проверяет только `Candidates.HasFocus()`).

В проекте с задачей и соседней задачей:
- Открыть `app.ShowDependencies(taskID)` для задачи с заголовком `Task title`. В `Candidates` два элемента, **элемент 0 — сама задача** (`refreshCandidates` сбрасывает выделение на индекс 0).
- Сфокусировать `Candidates` (`app.Application.SetFocus(editor.Candidates)` — `Candidates.HasFocus() == true`, `Candidates.GetItemCount() == 2`, подсказки содержат `a add`) и нажать `a` через реальный маршрут ввода tview (`app.handleKey` → `rootLayout.InputHandler`).
- Ожидаемый эффект клавиши из подсказки не происходит: `Current.GetItemCount()` остаётся 0 (было 0), а в статус выводится ошибка:
  `Error: Task title: dependency cycle: Task title depends on itself`
- Прямой вызов `editor.AddSelected()` возвращает ту же ошибку: `Task title: dependency cycle: Task title depends on itself` (обработчик `a` в `internal/tui/dependencies.go:101-105` делает `_ = editor.AddSelected()`, отбрасывая ошибку, хотя `setError` внутри `AddCandidateAt` показывает её в строке статуса).
- Та же проблема срабатывает по `Enter` в поле fuzzy-поиска (`SetDoneFunc` вызывает `_ = editor.AddSelected()`): после ввода пустого фильтра или такого текста, что первым матчем станет сама сущность, `Enter` направлен в само-зависимость вместо выбора реального кандидата.

## Причина (проверена по коду)

`internal/tui/dependencies.go`, метод `refreshCandidates()` (строки 200-210):
```go
entities := e.app.Service.Entities()
filtered := query.FilterEntities(entities, query.Filter{Kinds: []domain.Kind{domain.KindTask, domain.KindSubtask, domain.KindBug}})
e.matches = query.Fuzzy(filtered, e.Search.GetText())
```
Фильтруются только kind, **не исключаются** `e.entityID` (сама сущность) и ID из текущих `DependsOn` (`e.currentIDs` / `entity.DependsOn`). Доменный слой справедливо отклоняет цикл `depends on itself`, поэтому дефолтный кандидат в списке в принципе не может быть добавлен, но выставлен как выбираемый и рекомендованный подсказкой `a add`.

## Влияние

Первый кандидат по умолчанию и верхний fuzzy-матч часто оказываются самой сущностью — нажатие `a`/`Enter` вместо добавления связи выдаёт ошибку цикла. Уже добавленные зависимости также остаются в списке кандидатов и предлагаются повторно. Пользователь видит заведомо невалидные варианты и рекомендованную клавишу, которая на них падает.

## Предлагаемое исправление и проверки

- В `refreshCandidates` исключать из кандидатов `e.entityID` и ID уже существующих зависимостей сущности (`entity.DependsOn`), обновляя `matches` после добавления/удаления (refresh уже вызывается в `AddCandidateAt`/`RemoveCurrentAt`).
- Убедиться, что при добавлении/удалении выделение в `Candidates` не выскакивает в невалидный элемент, а пустой список кандидатов корректно отражается в подсказках (если список пуст, `a add`/`r` можно не показывать либо оставлять `Available` по фокусу — решить и зафиксировать).
- Тесты `tcell.SimulationScreen` (120×40 и 80×24): сама сущность и текущие зависимости отсутствуют в `Candidates` и в `e.matches`; нажатие `a` на первом кандидате по умолчанию добавляет зависимость без ошибки и уменьшает список кандидатов; `Enter` из fuzzy-поля с фильтром, ранее совпадавшим с самой сущностью, добавляет реального кандидата; стандартные `gofmt`, `go test`, `go vet`, `go build` проходят. Проверить UX-сценарии `dependencies-edit` / `dependencies-validation` и при изменении кадров обновить затронутые baselines по правилам AGENTS.md.
