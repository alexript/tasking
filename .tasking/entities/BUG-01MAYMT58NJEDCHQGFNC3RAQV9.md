---
schema: 1
id: BUG-01MAYMT58NJEDCHQGFNC3RAQV9
kind: bug
title: Escape при открытом выпадающем списке закрывает форму, а не список
priority: 30
parent: TSK-01MA0K2F35QVQE5PP7W7XPPS6M
created_at: 2026-12-28T15:37:55.221496744Z
updated_at: 2026-12-28T15:37:55.221496744Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Наблюдаемое поведение (оператор, 2026-12-28)

В редакторе с выпадающим списком при ОТКРЫТОМ списке нажатие Escape закрывает текущую форму, а не выпадающий список, как интуитивно ожидается. Несохранённые правки формы при этом теряются.

## Причина (проверено по коду, 2026-12-28)

tview сам умеет закрывать открытый список по Escape: обработчик `tview.DropDown` на `KeyEscape` вызывает `closeList` (tview v0.42.0 dropdown.go:555-561), и capture встроенного списка делает то же (dropdown.go:626). Но события проходят через captures всех контейнеров СНАЧАЛА (Application → страницы → Layout → Form → элемент): captures форм и экранов потребляют Escape безусловно и раньше, чем он дойдёт до DropDown:

- форма сущности: `entityForm.Form.SetInputCapture` — Esc → `cancel()` (internal/tui/forms.go:219-225); дропдауны kind (Create) и parent (Create/Move);
- настройки: Esc → `s.Close()` (internal/tui/settings.go:337-340); дропдауны Scope, Locale, Theme, NerdFont, GitTemplateOperation, ResetKey;
- поиск: Esc → `s.Close()` (internal/tui/search.go:163-166); дропдауны kind, state, group, sort;
- форма criteria: Esc → `f.close()` (internal/tui/criteria_form.go:454-459); дропдаун stateSelect;
- fixture-форма: тот же паттерн (internal/tui/fixture_form.go:498-503).

Тот же класс перехвата capture'ом родителя до сфокусированного поля уже фиксировался в редакторе зависимостей (TSK-01MA0K2F35QVQE5PP7W7XPPS6M).

Существующий декоратор `dropDownView` (internal/tui/dropdown.go) уже хранит обёрнутый DropDown и использует `IsOpen()` — источник состояния «список открыт» есть.

Тонкость для реализации: при открытом списке фокус лежит на ВСТРОЕННОМ `tview.List` дропдауна, а не на самом поле, поэтому `GetFocus()` возвращает List; helper должен определять открытый дропдаун и через это (например, проверкой `IsOpen()` у form items экрана, а не только у сфокусированного примитива).

## Требуемое поведение

- При открытом выпадающем списке Escape закрывает ТОЛЬКО список: форма остаётся открытой, фокус возвращается на поле дропдауна (штатное поведение tview `closeList`), правки формы сохраняются.
- Повторное Escape (список закрыт) закрывает форму/экран как сейчас.
- Выбор опции Enter/кликом и остальные клавиши не меняются; поведение при закрытом списке не меняется.
- Исправление централизованное (общий helper для captures форм и экранов со списками: forms.go, settings.go, search.go, criteria_form.go, fixture_form.go и остальных форм с дропдаунами), без копирования проверки по экранам; учёт dropDownView-декоратора.

## Проверки

- tcell.SimulationScreen 120×40 и 80×24: в форме сущности открыть дропдаун kind/parent (Enter) → Esc закрывает только список, форма открыта, фокус на поле, введённые поля не сброшены; второй Esc закрывает форму. Аналогично для settings (theme), search (фильтр) и criteria (state).
- Существующие тесты форм/settings/search и UX-сценарии не регрессируют; сценарии, где Esc нажимается при открытом списке (проверить change-theme, find-and-edit-task), при изменении наблюдаемого поведения — повысить версии success criteria; baselines по правилам AGENTS.md из свежих finished-прогонов.
- Стандартные: gofmt, go test ./..., go test -race ./..., go vet ./..., go build ., coverage ≥ 60%.

## Влияние

Среднее-высокое: пользователь, желая закрыть только список, теряет несохранённые правки формы (отмена формы); поведение противоречит интуиции и собственным возможностям tview, которое код блокирует.
