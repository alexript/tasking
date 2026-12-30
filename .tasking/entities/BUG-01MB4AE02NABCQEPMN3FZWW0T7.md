---
schema: 1
id: BUG-01MB4AE02NABCQEPMN3FZWW0T7
kind: bug
title: Полоска подсказок дописывает «… ? all keys» на страницах, где клавиша ? не открывает помощь
priority: 50
parent: TSK-01MAXWCY8CS87B6ZSFNQY50EDR
result: |-
    Исправлено выбором варианта «нейтральный суффикс многоточия на страницах без активной клавиши помощи» (без изменения клавиш и обработки ввода). Коммит: `5d8edcc` (`fix(tui): show plain ellipsis overflow when ? help key is not active`).

    Что изменено:
    1. `internal/tui/actions.go`: добавлен метод `ActionRegistry.ScreenKeyActive(page, key)` — находит `ScreenBinding`s, чьи `Pages` и transient-правила соответствуют `page` (та же фильтрация, что в `HintsFor`), с указанной клавишей (`KeyBinding` равенство), и проверяет их `Available` ВНЕ лока реестра. Подтверждено, что используемые `Available` предикаты опираются на `HasFocus()` и не вызывают `Application.GetFocus()` — безопасно при вызове под tview draw lock.
    2. `internal/tui/status.go`:
       - В `StatusView` добавлено поле `helpKeyProvider func() bool` и сеттер `SetHelpKeyProvider`.
       - `Draw` вызывает новый `fitHintsMode(s.text, width, helpKey)`. При переполнении ширины суффикс `l10n.Tr("tui.more_keys")` (`… ? all keys`) используется только при `helpKey == true`; при `helpKey == false` суффикс — нейтральное языконезависимое многоточие `" … "` (константный литерал знака препинания, как графические символы рамок/маркеров в `focused_form.go`; новых ключей локалей не потребовалось, `localetl` не менялся). Краевой случай очень узкой ширины (`suffixWidth >= width`) обрабатывается тем же `truncateText`. Старая функция `fitHints(text, width)` сохранена как обёртка `fitHintsMode(text, width, true)` — прежние тесты совместимы.
    3. `internal/tui/presentation.go` и `internal/tui/app.go`: добавлен `App.helpKeyActive()` и подключён через `a.Status.SetHelpKeyProvider(a.helpKeyActive)` сразу после `SetHintsProvider`. Логика: на `main` `?` работает как открытие помощи через `ActionHelp` (`Actions.Available(ActionHelp)`; на `main` фокус на дереве/Details, `handleKey` вызывает `Actions.Handle`), на остальных страницах — `ScreenKeyActive(page, runeBinding('?'))`, что покрывает активную `ActionRegressionHelp` на экранах регрессий (при истинном `helpAvailable`) и `ActionHelpClose` на странице `help` (где `?` закрывает помощь и реально обрабатывается). `Application.GetFocus()` из Draw НЕ вызывается — самодедлока под write-локом `draw()` нет (проверено тестами и race).
    4. `docs/keyboard-controls.md`: описание уточнено — при переполнении полоска завершается `… ? all keys` на страницах с активной клавишей помощи `?` и просто `…` (без `?`) на формах и других страницах без помощи.

    Проверки и тесты:
    - Контрактный тест `TestNonTransientPageHintsContract` расширен: для каждой из 61 не-transient страниц в двух разрешениях (120×40 и 80×24) после полного рендера дополнительно рисуется `app.Status` на SimulationScreen шириной 40 (гарантированное переполнение длинных наборов) и проверяется отрисованная строка: при `!helpKeyActive()` строка не содержит `?`; при `helpKeyActive()` и переполнении — содержит `?`.
    - Новый `internal/tui/status_more_keys_test.go`:
      - Сквозной SimulationScreen тест: на `settings` отрисованная полоска при переполнении не содержит `?`, и реальный ввод `?` через маршрут `routeRune` → `handleKey` оставляет `frontPage == "settings"` (Help не открывается); на `main` переполненная полоска содержит локализованный суффикс с `?`, ввод `?` открывает `help`, повторное `?` в `help` возвращает на `main`.
      - Юнит-тест `fitHintsMode` для обеих веток суффикса и текста без переполнения.
    - Полный стандартный прогон завершился с `SUFFIX_EXIT=0`: `gofmt`, `go test ./...`, `go vet ./...`, `go build`, полный `go test -race ./...` и `scripts/check-coverage.sh` (общее покрытие 86.2%, >= 60%). Временные файлы `coverage.out` удалены.
    - На свежем нестейлом MCP (`server_stale=false`, `server_commit=5d8edcc`) прогнан `tasking_ux_replay` всех 21 UX baselines: 20 из 21 проходят с `goal=true`, `source_goal=true` и всеми критериями `same`/`current_achieved`. Единственный непроходящий — прежний известный `ready-work-empty-refresh` с теми же двумя критериями (`work_appears_after_unblock`, `enter_opens_unblocked_work`) из-за уже открытого отдельного бага `BUG-01MB3NHY4K4D4VC84Z2WN9ESVR` (`storage_write` ULID), не связанного с полоской подсказок. Перезапись baselines/GIF не потребовалась (полоски в широких записях не переполнялись на не-help страницах). `tasking_validate` → `valid: true`, рабочее дерево чистое.
created_at: 2026-12-30T20:31:57.525066893Z
updated_at: 2026-12-30T20:57:59.670857401Z
completed_at: 2026-12-30T20:57:59.670857401Z
reopened_at: null
deleted_at: null
---

Обнаружено при аудите контекстных подсказок в `SUB-01MAXY63Z5YWZW53G2BC240VFT` (2026-12-30).

## Наблюдаемое поведение и причина (проверено по коду)
1. `internal/tui/status.go` `fitHints(text, width)`: при переполнении полоски подсказок шириной экрана/панели текст обрезается и дописывается `l10n.Tr("tui.more_keys")`, значение которого во всех локалях содержит `?` (en-US: `' … ? all keys '`).
2. Но клавиша `?` открывает помощь только на главной странице (`main`) и на экранах регрессий (собственные обработчики `?` и `ActionRegressionHelp`):
   - `internal/tui/presentation.go:260` регистрирует `ActionHelp` (`?` → `ShowHelp()`) как обычный глобальный `Action` в `ActionRegistry`.
   - `internal/tui/navigation.go:148-161` (`App.handleKey`) выполняет `a.Actions.Handle(event)` ТОЛЬКО при `page == "main"`; на всех остальных страницах возвращает событие странице без вызова глобальных действий.
   - `core_screen_bindings.go` регистрирует `?` только на странице `help` (закрытие помощи `Esc`/`?`) и в регрессиях (`ActionRegressionHelp` в `regressions.go:142`). На формах, `settings`, `ready`, `trash`, `dependencies` и т.п. клавиша `?` помощь НЕ открывает (в текстовом поле вводит символ `?`).

Итог: на узкой полоске (например 80 колонок) формы или `settings` отображают обещание «… ? all keys», хотя `?` в этом контексте мёртвая — нарушение основного инварианта задачи «каждая показанная подсказка реально обрабатывается». Контрактный тест `page_hints_contract_test.go` проверяет строку `HintsFor` и не ловит суффикс `fitHints`, который добавляется только при Draw.

## Что сделать и проверки
- Варианты решения (выбрать и зафиксировать): передавать в `fitHints` признак доступности помощи (наличие активного help binding/обработчика на текущей `frontPage` и фокусе) и использовать на таких страницах нейтральное многоточие без `?` (или новый ключ `localetl` во всех 9 локалях, например `…`); либо сделать `?` реально доступной вне текстового ввода на всех экранах, где это безопасно (тогда синхронизировать `ScreenBindings` и контрактный тест).
- Тест через `tcell.SimulationScreen` на ширине 80 (узкая полоска с переполнением): суффикс не содержит `?`, если `?` на странице не открывает help; содержит `?` там, где `?` работает. Расширить контрактный тест проверкой итоговой отрисованной строки `StatusView` после `fitHints`.
- Стандартные проверки `gofmt`, `go test`, `vet`, `build`.
