---
schema: 1
id: BUG-01MASVS2JWQDFS8GFDB7289V8N
kind: bug
title: 'Flaky DATA RACE: tview Box.SetRect из Flex.Draw при полном go test -race ./...'
priority: 40
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: |-
    Гонка воспроизведена и исправлена (коммит a1252c9).

    Виновник: тест-хелпер clickListRow (internal/tui/mouse_selection_test.go) вызывал layout.Draw(screen) на горутине теста после запуска app.Run() в фоне. Event loop и тест одновременно рисовали одно дерево layout: гонка detailsPanel.Draw → TextView.ScrollTo (запись, горутина теста) против detailsPanel.Draw → TextView.GetScrollOffset (чтение, event loop), адрес 0x...8268/0x...8278; исходный обрезанный стек (Box.SetRect из Flex.Draw) — та же гонка.

    Воспроизведение: 8 последовательных полных прогонов go test -race ./... (параллельные 6 прогонов OOM-убиты, на машине 3.8 ГБ RAM) — гонка поймана в прогоне 5 в TestDocumentsMouseClickOpensClickedRow, полный лог сохранён.

    Проверка кода: остальные тесты с прямым Draw (mouse_test, agent_test, search_test и др.) рисуют в тестах, где app.Run() не запущен; watcher, spinner и session timer мутируют примитивы только через queueUpdate. Единственное нарушение — clickListRow.

    Исправление: settle-draw и чтение GetInnerRect перенесены в один QueueUpdateDraw-колбэк — вся мутация layout теперь в UI event loop.

    Проверки: целевые тесты ×5 под -race — ок; 2 полных прогона go test -race ./... — ок (exit=0); go vet ./... — ок; go build . — ок.
created_at: 2026-12-26T19:03:27.580896075Z
updated_at: 2026-12-26T19:59:45.599806936Z
completed_at: 2026-12-26T19:59:45.599806936Z
reopened_at: null
deleted_at: null
---

## Проблема (обнаружено 2026-12-26 при прогоне go test -race ./... после рефакторинга констант путей)

Единичное срабатывание детектора гонок при полном параллельном прогоне `go test -race ./...`:

```
WARNING: DATA RACE
Write at ... by goroutine 213:
  github.com/rivo/tview.(*Box).SetRect()  box.go:130
  github.com/alexript/tasking/internal/tui.(*detailsPanel).SetRect()
  github.com/rivo/tview.(*Flex).Draw()  flex.go:189
```

## Статус воспроизведения (2026-12-26)

- Всего полных прогонов `go test -race`: 6 — гонка поймана 1 раз (первый прогон после рефакторинга 7cf3f11).
- Чистые прогоны: `go test -race ./internal/tui/` (89.8 с), два полных `-count=1` подряд, полный `-count=1` под нагрузкой 4 CPU-burner'ов — 0 гонок.
- Лог первого (единственного) срабатывания обрезан конвейером `| head` — вторая сторона гонки и пакет неизвестны.

## Что проверено в коде

- Watcher-поток (internal/tui/watch.go) целиком идёт через `a.queueUpdate` — вне event loop примитивы не мутирует.
- Spinner-горутина (presentation.go:112) пульсирует через `a.queueUpdate` — безопасна.
- Сессионный таймер (session.go:94) вызывает `a.queueUpdate(a.flushSession)` — безопасен.
- Рефакторинг констант не затрагивал горутины и draw-логику — гонка латентная, таймингозависимая.

## Влияние

Flaky-failure CI/локальных прогонов: полный race-прогон может редко и нестабильно падать (~1/6 прогонов), перезапуск маскирует проблему.

## Что сделать

- Воспроизвести с сохранением полного лога (`go test -race ./... > race.log 2>&1`, без `| head`; при необходимости несколько прогонов под нагрузкой), определить тест и вторую сторону гонки.
- Проверить, что мутации detailsPanel/панелей происходят только в UI event loop (QueueUpdateDraw), а чтение rect/текста из тестов — через синхронизированные пути.
