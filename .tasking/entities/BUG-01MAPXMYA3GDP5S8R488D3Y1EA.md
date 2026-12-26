---
schema: 1
id: BUG-01MAPXMYA3GDP5S8R488D3Y1EA
kind: bug
title: 'DATA RACE: Pages.RemovePage против event loop в delete-confirm (TestConfirmDeleteButtonsAreSeparatedAndSafeToClick падает под -race)'
priority: 40
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: 'Дубликат BUG-01MAQ7F97ESREEPTJA8EWE0CN1 — та же гонка в TestConfirmDeleteButtonsAreSeparatedAndSafeToClick (Pages.RemovePage в event loop против GetFrontPage из тест-горутины). Исправлено коммитом 4b4e9c9: within() маршаллит проверки в UI-горутину через QueueUpdateDraw; `go test -race ./...` стабильно зелёный (-count=10 на целевом тесте, полный прогон без WARNING). Отдельных действий не требуется.'
created_at: 2026-12-25T15:38:25.98765533Z
updated_at: 2026-12-26T12:31:58.727841338Z
completed_at: 2026-12-26T12:31:58.727841338Z
reopened_at: null
deleted_at: null
---

## Что происходило

При race-прогоне `go test -race ./internal/tui/` падает TestConfirmDeleteButtonsAreSeparatedAndSafeToClick: детектор фиксирует DATA RACE в tview — `Pages.RemovePage` (pages.go:106-110) одновременно пишет и, через внутренний вызов `HasFocus` (pages.go:265), читает состояние страниц. Стек: клик/Enter по кнопке модального подтверждения удаления → App.finishDelete (internal/tui/lifecycle.go:114) → Pages.RemovePage, параллельно с циклом отрисовки Application.Run.

## Точная ошибка

WARNING: DATA RACE — Write at pages.go:110 (RemovePage) vs Read в HasFocus, вызванной из того же RemovePage; второй конкурирующий доступ из application.go (fireMouseActions / event loop).

## Ожидаемое поведение

Race-прогон зелёный; удаление страницы модального подтверждения синхронизировано с циклом отрисовки/обработки событий (QueueUpdateDraw или сериализация доступа к Pages).

## Влияние

`go test -race ./...` ненадёжен как сигнал регрессий для сценария delete-confirm; гонка потенциально проявляется и в реальном использовании (медленные машины).

## Примечание

Воспроизводится на чистом дереве (git stash) — не связано с текущими незакоммиченными изменениями форм. Обнаружено 2026-12-25 при проверках по задаче TSK-01MAPR05HCX0CKBRJKKQJGDSSQ.
