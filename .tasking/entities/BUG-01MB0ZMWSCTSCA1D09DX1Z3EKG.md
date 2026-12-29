---
schema: 1
id: BUG-01MB0ZMWSCTSCA1D09DX1Z3EKG
kind: bug
title: Нажатие q при открытом списке дропдауна завершает приложение
priority: 30
parent: TSK-01MA0K2F35QVQE5PP7W7XPPS6M
result: |-
    Исправлено в коммите 7299267 (`fix: обрабатывать q в открытом дропдауне`).

    `dropDownView.Draw` теперь регистрирует у приложения открытый выпадающий список и очищает регистрацию после закрытия. App-level keyboard capture через `App.acceptsRuneInput` учитывает это состояние: при открытом списке `q` передаётся встроенному prefix-поиску и не вызывает `Application.Stop`. Обычные `tview.List` в дереве, корзине и навигации не получили текстового исключения, поэтому их поведение не изменилось. Обновлена `docs/keyboard-controls.md`.

    Регрессионный `tcell.SimulationScreen` тест использует реальный event loop: форма сущности → открытие kind → `q` выделяет пункт `quartz` через prefix-поиск, приложение продолжает работать и список остаётся открытым → Enter выбирает `quartz` и закрывает список. Существующие тесты Escape, фокуса и изоляции открытого дропдауна проходят.

    Проверки: `go test ./internal/tui`, `go test ./...`, `go vet ./...`, `go build .`, coverage-тесты и `scripts/check-coverage.sh coverage.out` прошли; покрытие 84.9% (минимум 60%). `go test -race ./...` неприменим на текущей платформе: `-race is not supported on windows/arm64`.
created_at: 2026-12-29T13:25:45.900068771Z
updated_at: 2026-12-29T19:22:03.9570242Z
completed_at: 2026-12-29T19:22:03.9570242Z
reopened_at: null
deleted_at: null
---

## Наблюдаемое поведение (агент, 2026-12-29)

При ОТКРЫТОМ выпадающем списке (фокус на встроенном tview.List дропдауна) нажатие `q` завершает приложение. Список поддерживает prefix-поиск: любые руны, включая `q`, уходят в префикс (tview dropdown.go:626-631, «All other keys are passed to the input field»), но app-level capture (internal/tui/navigation.go:150-160, `handleKey`, ветка `page != "main"`) видит `q` с нефокусным на текст примитивом (List отсутствует в acceptsRuneInput, navigation.go:181-187) и вызывает Application.Stop().

Воспроизведение: открыть форму сущности (Insert), открыть дропдаун kind (Enter), нажать `q` (префикс «q…») — приложение закрывается. Затронуты все страницы с дропдаунами: entity-form, settings, search, criteria-form, fixture-form, logic-create, epic-group-form.

## Причина (проверено по коду, 2026-12-29)

acceptsRuneInput (internal/tui/navigation.go:181-187) не знает о состоянии «список дропдауна открыт»: GetFocus() возвращает встроенный List, по которому нельзя найти владельца-дропдаун; грубое включение *tview.List в acceptsRuneInput нельзя — списки навигации (дерево, критерии, fixtures, trash) должны оставаться quit-по-q.

## Требуемое поведение (направление, решить при выполнении)

- `q` при открытом списке дропдауна не завершает приложение (руна уходит в prefix-поиск списка).
- Варианты: определить открытый дропдаун централизованно (по образу anyDropDownOpen из BUG-01MAYMT58NJEDCHQGFNC3RAQV9 — helper на items форм; либо dropDownView-декоратор отмечает открытый список на App), и в handleKey/acceptsRuneInput учитывать это состояние; либо подписка dropDownView на открытие/закрытие списка.
- Тот же класс «capture/app-уровень не знает об открытом списке», что и BUG-01MAYMT58NJEDCHQGFNC3RAQV9.

## Проверки

- SimulationScreen: форма сущности, открытый список kind → `q` не завершает приложение, символ попадает в prefix; при закрытом списке поведение `q` не меняется.
- Стандартные gofmt/go test/-race/vet/build/coverage.

## Влияние

Среднее: потеря данных не происходит (форма не закрывается), но приложение неожиданно завершается при обычном префиксном поиске в списке.

## Файлинг

По конвенции BUG-01MB0FBYXJYMKVPZ1SK02VH7VP: узкого контейнера по eргономике TUI-дропдаунов нет, баг создан под открытой задачей TSK-01MA0K2F35QVQE5PP7W7XPPS6M, в рамках которой выполнялся связанный BUG-01MAYMT58NJEDCHQGFNC3RAQV9.
