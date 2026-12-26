---
schema: 1
id: BUG-01MAQ7F97ESREEPTJA8EWE0CN1
kind: bug
title: 'Data race в TestConfirmDeleteButtonsAreSeparatedAndSafeToClick: RemovePage/HasFocus Pages из mouse-handler модального диалога удаления'
priority: 30
parent: TSK-01MAP1RH35TK6SEKS4JHCD1BH2
result: |-
    Исправлено коммитом 4b4e9c9.

    ## Причина

    Гонка была в тесте, а не в продуктовом коде. Полный стек race-детектора (воспроизведён: `go test -race ./internal/tui/ -run TestConfirmDeleteButtonsAreSeparatedAndSafeToClick -count=10`):

    - Write: UI-горутина корректно обрабатывает инжектированный клик → Modal button handler → finishDelete → Pages.RemovePage (всё внутри event loop — по модели tview).
    - Read: тест-горутина — хелпер within() поллил `app.Pages.GetFrontPage()` напрямую, пока event loop мутировал Pages. tview-примитивы не потокобезопасны: весь доступ должен идти через UI-горутину.

    Продуктовый путь клика целиком исполняется в event loop, сервисный слой (Service.Get для проверки удаления) защищён своим мьютексом, SimulationScreen внутренне локнут — изменять продуктовый код не потребовалось.

    ## Исправление

    within() в TestConfirmDeleteButtonsAreSeparatedAndSafeToClick теперь выполняет проверку в UI-горутине через Application.QueueUpdateDraw (тот же паттерн, что используют остальные SimulationScreen-тесты). Комментарий в коде фиксирует, почему читать Pages из тест-горутины нельзя.

    ## Проверки

    - `go test -race ./internal/tui/ -run TestConfirmDelete -count=10` — зелёно.
    - Полный `go test -race ./...` — зелёный end-to-end, WARNING: DATA RACE отсутствуют: обязательная race-проверка из AGENTS.md снова выполнима.
    - gofmt, go vet — чисто.
created_at: 2026-12-25T18:30:06.318850933Z
updated_at: 2026-12-26T11:33:32.801766613Z
completed_at: 2026-12-26T11:33:32.801766613Z
reopened_at: null
deleted_at: null
---

## Что происходило

Прогон `go test -race ./internal/tui/ -count=1` (2026-12-25, ветка с непрофильными изменениями в dependencies editor) упал с WARNING: DATA RACE в TestConfirmDeleteButtonsAreSeparatedAndSafeToClick.

## Точное наблюдение

Проверено через `git stash` на чистом дереве: гонка воспроизводится и без изменений кода — она пресуществующая, не связана с текущей веткой.

Стек гонки:
- Write: `tview.(*Pages).RemovePage` (pages.go:110) из `tui.(*App).finishDelete` (internal/tui/lifecycle.go:114), вызван через Modal button handler `ConfirmDelete.func1` → `newConfirmModal.func1` (internal/tui/lifecycle.go:80,101).
- Конфликтующее обращение — чтение/запись страниц Pages из другой горутины (Modal MouseHandler/Button).

Гипотеза: клик по кнопке модального диалога подтверждения удаления вызывает finishDelete синхронно из mouse-handler, в то время как tview перерисовывает/проверяет фокус Pages из UI-горутины; RemovePage вызывает HasFocus, идущий по тем же структурам без синхронизации.

## Влияние

`go test -race ./...` стабильно красный на непрофильных ветках; агент вынужден отличать пресуществующую гонку от регрессий и не может выполнить обязательную проверку race по AGENTS.md.

## Предложение

Воспроизвести стабильно (`go test -race ./internal/tui/ -run TestConfirmDeleteButtonsAreSeparatedAndSafeToClick -count=10`), сериализовать доступ к Pages (маршаллинг изменений страниц в UI-горутину через Application.QueueUpdateDraw, как принято в tview), зафиксировать изоляцию тестом.
