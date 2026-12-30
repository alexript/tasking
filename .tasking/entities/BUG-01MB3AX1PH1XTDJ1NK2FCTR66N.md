---
schema: 1
id: BUG-01MB3AX1PH1XTDJ1NK2FCTR66N
kind: bug
title: Дедлок StatusView.Draw -> Available -> Application.GetFocus с tview mutex
priority: 40
parent: TSK-01MAXWCY8CS87B6ZSFNQY50EDR
result: |-
    Исправлено в коммите ca6bac0 (`feat(tui): contextual key hints for all forms, pages, and modals`). Причина подтверждена по исходникам tview v0.42.0: Application.draw() удерживает write-lock Application, поэтому вызов Application.GetFocus() (берёт RLock) внутри Available(), вычисляемого из StatusView.Draw через hintsProvider, приводил к самодедлоку.

    Решение: все Available()-предикаты контекстных привязок переведены с Application.GetFocus() на прямой виджетный HasFocus() (не захватывает мьютекс Application); для логических quick-open/search добавлены поля App (activeLogicQuickOpen/activeLogicSearch) для фокус-проверок Input/List; helpAvailable регрессий проверяет HasFocus конкретных текстовых полей и anyDropDownOpen вместо acceptsRuneInput(GetFocus()). Правило «Available не берёт локи tview draw» зафиксировано в комментарии ScreenBinding. Регрессионный тест TestStatusHintsFocusPredicatesDrawUnderApplicationLock (internal/tui/screen_bindings_test.go) вызывает ForceDraw() с фокус-зависимыми привязками и таймаутом 3 с; ранее зависавший TestDependencyEditorMouseClickRemovesClickedRow проходит. Проверки: go test ./..., go test -race ./... (все пакеты), go vet ./..., go build ., покрытие 85.0%.
created_at: 2026-12-30T11:20:56.273162188Z
updated_at: 2026-12-30T11:36:10.765480376Z
completed_at: 2026-12-30T11:36:10.765480376Z
reopened_at: null
deleted_at: null
---

## Проблема
При регистрации focus-dependent ScreenBinding с Available(), вызывающим a.Application.GetFocus() (core_screen_bindings.go, focus == ...), тест TestDependencyEditorMouseClickRemovesClickedRow (internal/tui/dependencies_test.go:79, app.Run в горутине) зависает на 5+ минут.

## Стек дедлока (SIGQUIT tui.test)
- UI-горутина: Application.Run -> Application.draw -> Flex.Draw -> StatusView.Draw (internal/tui/status.go:41 вызывает hintsProvider) -> App.hints -> ActionRegistry.HintsFor (actions.go:243 вызывает binding.Available()) -> closure core_screen_bindings.go:86 -> tview.Application.GetFocus() блокируется на sync.RWMutex.RLock() (application.go:860).
- Параллельная горутина (newAppBase func1 -> rememberSelectionLocked.func1 -> session.go:104 -> QueueUpdateDraw, app.go:282) блокируется в QueueUpdateDraw. Другая горутина держит write lock Application (SetFocus/InputHandler), ожидая завершения draw.

## Причина
StatusView.Draw вычисляет контекстные подсказки синхронно внутри отрисовки tview. Available()-предикаты, вызывающие Application.GetFocus(), захватывают RWMutex tview в состоянии, конфликтующем с writer/QueueUpdateDraw, хотя StatusView уже имеет кэш и существующий механизм пересчёта на key/page switch.

## Обходной путь / ожидаемое решение
Не вызывать блокирующий Application.GetFocus() из Available() во время StatusView.Draw: отслеживать последний известный фокус на стороне App (обновляя после InputHandler/переходов) либо вычислять focus-dependent подсказки вне draw и обновлять Status.SetHints в обработчике ввода/фокуса. Регрессионный тест: screen с Available(GetFocus()) + параллельный QueueUpdateDraw/SetFocus проходит без дедлока под -race.
