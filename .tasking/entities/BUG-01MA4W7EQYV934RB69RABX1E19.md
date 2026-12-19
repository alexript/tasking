---
schema: 1
id: BUG-01MA4W7EQYV934RB69RABX1E19
kind: bug
title: Периодически не работает выход из программы по q
priority: 10
parent: TSK-01MA4QD6S8FEEN7YX51CPKASKB
result: 'Корневая причина найдена и исправлена в коммите ed6823e; reopen и вердикт пользователя подтверждены. tview Box.MouseHandler по MouseLeftDown фокусирует любой примитив под курсором (tview v0.42 box.go:239-244, textview.go:1395-1397): клик по Details/Dependencies уводит фокус с дерева, а handleKey обрабатывал зарегистрированные действия только при focus == a.Tree — молча пропадали ВСЕ горячие клавиши, включая q, что соответствует наблюдению пользователя (в том числе «сразу со старта», когда фокус не дошёл до дерева). Первичный фикс 4f79e96 был симптоматическим (вернул только q) — отозван: HandleQuit и quitBindingActive удалены. Правильное решение: handleKey привязан к активной странице (Pages.GetFrontPage() == "main"), а не к фокусу; на main действия работают при любом фокусе, кроме текстовых вводов (Form/InputField/TextArea/DropDown), другие страницы оставляют свои клавиши и Esc, Ctrl-C без изменений; UX-снапшот снова Enabled: page == "main" (теперь точно). Дополнительно закрыта дыра того же класса: tview.Modal не обрабатывает Esc — confirm-delete и agent-permission теперь закрываются по Esc (без удаления / deny). Воспроизведение и регрессия: TestHotkeysSurviveMouseFocusRealEventLoop (реальный цикл событий SimulationScreen: клавиши со старта работают, клик мышью в Details уводит фокус, после клика клавиши продолжают работать), internal/tui/navigation_test.go, TestConfirmDeleteClosesOnEscapeWithoutDeleting. Полные test/race/vet/build проходят.'
created_at: 2026-12-18T15:27:15.710966453Z
updated_at: 2026-12-19T08:21:20.085996888Z
completed_at: 2026-12-19T08:21:20.085996888Z
reopened_at: 2026-12-19T08:19:37.572193466Z
deleted_at: null
---

## Симптом

Во время работы TUI периодически пропадает реакция на горячие клавиши, включая `q` (application.quit). Пользователь подтвердил 2026-12-19: отваливаются не только `q`, а вообще все глобальные клавиши; иногда сразу со старта приложения.

## Ожидаемое поведение

Зарегистрированные действия (u/n/+/-/[]/d/b/q/r/s/?/v/o/t/x/e/m/D/A/P/W) реагируют на главном экране независимо от того, какая панель получила фокус (например, после клика мышью в Details/Dependencies); на других экранах их собственные клавиши и Esc работают; текстовые вводы получают символы буквально; Ctrl-C всегда завершает приложение.

## Корневая причина (подтверждена воспроизведением)

tview Box.MouseHandler по MouseLeftDown вызывает setFocus на любом примитиве под курсором (tview v0.42, box.go:239-244; textview.go:1395-1397). Клик по Details/Dependencies уводит фокус с дерева, а handleKey (internal/tui/navigation.go) обрабатывал зарегистрированные действия только при focus == a.Tree: все действия, включая quit, молча пропускались. Первичный фикс 4f79e96 (глобальный quit вне фокуса дерева) был симптоматическим: он вернул только q и не покрывал остальные клавиши и сценарий «сразу со старта», когда фокус не на дереве.

Дополнительно tview.Modal не обрабатывает Esc: на confirm-delete и agent-permission клавиши не давали результата до выбора кнопки.

## Исправление (правильное)

handleKey привязан к активной странице (Pages.GetFrontPage() == "main"), а не к фокусу: на main зарегистрированные действия работают при любом фокусе, кроме текстовых вводов (Form/InputField/TextArea/DropDown); на других страницах пропуск событий в их input capture; Ctrl-C не изменился. UX-снапшот вернулся к Enabled: page == "main" (теперь это точно). Модалам confirm-delete и agent-permission добавлена обработка Esc (закрытие без удаления / deny). Воспроизведение: TestHotkeysSurviveMouseFocusRealEventLoop (реальный цикл событий + SimulationScreen: клавиши со старта, клик мышью в Details, клавиши после клика) и unit-тесты internal/tui/navigation_test.go, TestConfirmDeleteClosesOnEscapeWithoutDeleting.
