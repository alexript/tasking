---
schema: 1
id: BUG-01MB3X015C945HG8AD5HNSTFF0
kind: bug
title: Список Candidates в редакторе зависимостей включает саму сущность и уже добавленные зависимости
priority: 50
parent: TSK-01MB0V3HX253NQXB0NM7VRA72F
result: |-
    Исправлено в общем редакторе зависимостей TUI. Коммиты: `a105f11` (`fix(tui): exclude self and current dependencies from candidates list` — код, тесты, сценарий и docs) и серверный коммит `301dd72` (обновлённый baseline `dependencies-validation`). Незакоммиченные изменения, замеченные в процессе, были зафиксированы этим коммитом `a105f11` сразу после допроверки полного race и покрытия; дерево чистое.

    Что сделано:
    1. `internal/tui/dependencies.go`:
       - `refreshCandidates()` удаляет из карты отфильтрованных кандидатов `e.entityID` и все ID из текущих `entity.DependsOn` (через `Service.Get` напрямую, а не полагаясь на `e.currentIDs`, которая при первом открытии ещё не заполнена — `refreshCandidates` вызывается до `refreshCurrent`). `refreshCandidates` уже вызывается после добавления и удаления, поэтому список всегда актуален.
       - Выделение в `Candidates` ограничивается диапазоном валидных индексов (`min(max(0, prev), count-1)`, для пустого списка 0), без вылета за пределы списка после добавления/фильтрации.
       - Удалён мёртвый путь `RemoveHighlightedCandidate` и обработка клавиши `r` на списке `Candidates` (ранее она позволяла удалять зависимость именно из-за наличия текущих зависимостей в списке кандидатов). `r` теперь работает только на списке `Current` — это полностью совпадает с существующим описанием в `docs/keyboard-controls.md`.
    2. Подсказки (`internal/tui/core_screen_bindings.go`): принято и зафиксировано решение скрывать недоступные подсказки при пустом списке. `ActionDependenciesAdd` (`a add`) доступен только при фокусе на `Candidates` и `Candidates.GetItemCount() > 0`; `ActionDependenciesRemove` (`r remove`) — только при фокусе на `Current` и `Current.GetItemCount() > 0`. Проверено и в тестах, и живыми снимками статусной строки в UX-прогоне.
    3. UX-контролы (`internal/tui/ux_controls.go`): добавлены контролы `dependencies.candidates` и `dependencies.current` (`Value` — текст выделенного пункта или пустая строка для пустого списка, `Text` — все строки списка, как для `regression-plan-form.cases`) для прямой проверки содержимого списков критериями сценариев.
    4. Сценарий `dependencies-validation.yaml` обновлён согласованно с исправленным поведением (версия `1 → 2`):
       - Цель больше не требует «попытаться добавить Work task самому в себя из списка и получить Error» — после фикса самой сущности в списке нет (доменный запрет циклов при этом полностью сохранён и продолжает проверяться для прямого и транзитивного циклов из UI, а также для ошибки зависимости у epic/story).
       - Критерий `self_reference_error` заменён на `self_not_offered_candidates_valid` (`control_id: dependencies.candidates`, `expected: Direct task`, `page: dependencies` — список кандидатов содержит валидные задачи на странице редактора). В маршруте дополнительно проверено на снимке, что при фильтре `Work` список кандидатов Work task вообще не содержит (пустой `Text`), а на нефильтрованном списке нет ни `Work task`, ни текущей `Existing dependency`.
    5. Документация `docs/keyboard-controls.md`: уточнено, что список кандидатов не включает саму сущность и уже добавленные зависимости, а подсказки `a add`/`r remove` зависят от фокуса на соответствующем непустом списке.

    Тесты и проверки:
    - Новый `internal/tui/dependencies_candidates_test.go` на `tcell.SimulationScreen` для 120×40 и 80×24: сама сущность и текущие зависимости отсутствуют и в `matches`, и в строках `Candidates` и в UX-контроле `dependencies.candidates`; нажатие `a` на первом кандидате по умолчанию (без фильтра) добавляет реальную зависимость без ошибки в статусе и уменьшает список на 1; `Enter` из fuzzy-поля Search добавляет реального оставшегося кандидата; при пустом списке подсказки `a add`/`r remove` скрыты и нажатие `a` безвредно.
    - Обновлены существующие тесты `dependencies_test.go` (отсутствие текущих зависимостей и самой сущности в `Candidates`, `r` удаляет только из `Current`, доменный цикл через соседа по-прежнему даёт `ErrDependencyCycle` без изменения файла), `screen_bindings_test.go` (подсказки add/remove по фокусу на непустых списках + пустой список без `a add`) и контракт `page_hints_contract_test.go`.
    - Полные проверки: `gofmt`, `go test ./...`, `go vet ./...`, `go build`, `go test -race ./...` (все пакеты ok), покрытие 86.1% (`scripts/check-coverage.sh` пройден). `tasking_validate` → `valid: true`.
    - UX на нестейлом MCP (`server_stale=false` до и после):
      - `dependencies-edit` существующий baseline прогнан через `tasking_ux_replay` (`RPT-01MB470JJ4VVT7D36WYP8M74CN`) — `goal=true`, `source_goal=true`, все критерии `same`/`current_achieved` (`bad=[]`); `tasking_ux_compare` — `regressed=[]`, `new=[]`, `incompatibilities=[]`. Baseline не менялся (маршрут и кадры по критериям воспроизводятся).
      - `dependencies-validation` обновлён из свежего интерактивного прогона `RPT-01MB473TANKTVV3GZ44TX4N2JE` (53 шага — укладывается и в сценарный лимит `max_steps: 120` при replay; 10/10 критериев `achieved=true`, `goal_achieved=true`; сохранено без `allow_stale_server`, `server_stale=false`). Replay нового baseline по имени: `RPT-01MB473XAXFXSW1YTJEBG30Q1W` — `goal=true`, `source_goal=true`, все критерии `same`/`current_achieved`; `tasking_ux_compare` свежего отчёта с replay — `regressed=[]`, `new=[]`, `incompatibilities=[]`. Других сценариев с `page: dependencies` нет.
created_at: 2026-12-30T16:37:08.396651881Z
updated_at: 2026-12-30T19:34:33.567329993Z
completed_at: 2026-12-30T19:34:33.567329993Z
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
