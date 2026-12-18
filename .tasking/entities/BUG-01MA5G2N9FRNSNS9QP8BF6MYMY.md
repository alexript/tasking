---
schema: 1
id: BUG-01MA5G2N9FRNSNS9QP8BF6MYMY
kind: bug
title: TUI UX-тест изменяет controls вне UI loop во время Draw
priority: 5
parent: TSK-01MA4T9Y14GWYF9YPVZ58WQ1FD
result: '`TestUXDriverRejectsInvalidInput` больше не вызывает `SetUXControlEnabled` из тестовой goroutine напрямую. Mutation выполняется callback через существующий `UXDriver.syncWith`: callback работает в UI event loop, а возврат происходит после последующего Draw, что устраняет конкуренцию `SetDisabled`/map mutation с чтением primitives при отрисовке. Проверка disabled control сохранена; lifecycle cleanup обеспечивается существующим `startTestUXDriver`. Коммит `3dcbf1b` (`test: synchronize UX control mutation`). Исходный 20-кратный race baseline гонку не воспроизвёл. После исправления прошли `go test -race ./internal/tui -run ''^TestUXDriverRejectsInvalidInput$'' -count=100`, полные `go test ./...` и `go test -race ./...`, `go vet ./...`, `go build .`.'
created_at: 2026-12-18T21:14:10.09504227Z
updated_at: 2026-12-18T23:01:56.34178234Z
completed_at: 2026-12-18T23:01:56.34178234Z
reopened_at: null
deleted_at: null
---

## Наблюдаемое поведение
Полный `go test -race ./...` во время работы над независимой задачей `reopened_at` завершился DATA RACE в `TestUXDriverRejectsInvalidInput`.

Тестовая goroutine напрямую вызывает `app.SetUXControlEnabled` (`internal/tui/ux_driver_test.go:159`), что приводит к `InputField.SetDisabled` и `TextArea.SetDisabled` (`internal/tui/ux_controls.go:143`). Параллельно UI goroutine `Application.Run` выполняет `QueueUpdateDraw`/`Draw` и читает `Box.HasFocus` и `TextArea.Draw`. Race detector показал запись полей disabled/focus в тестовой goroutine одновременно с чтением в draw goroutine.

## Ожидаемое поведение
Все изменения tview primitives в UX driver/tests происходят через UI event loop и завершаются синхронизацией перед возвратом действия. `go test -race ./...` стабильно проходит без прямого доступа тестовой goroutine к widgets во время Draw.

## Влияние
Обязательный полный race workflow становится нестабильным и может блокировать интеграцию независимых изменений. Прямой `SetUXControlEnabled` также является потенциальным источником гонки в любом не-UI вызывающем коде.

## Воспроизведение и исправление
Выполнить `go test -race ./internal/tui -run '^TestUXDriverRejectsInvalidInput$' -count=20`. Проверить вызовы `SetUXControlEnabled` в `ux_driver_test.go:159` и соседних тестах. Перевести mutation на `Application.QueueUpdateDraw` с подтверждением выполнения либо на публичное UX-действие driver, сохранив проверяемый сценарий invalid input. Добавить повторяемый race regression и проверить отсутствие goroutine leaks после закрытия driver.
