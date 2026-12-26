---
schema: 1
id: BUG-01MASVS2JWQDFS8GFDB7289V8N
kind: bug
title: 'Flaky DATA RACE: tview Box.SetRect из Flex.Draw при полном go test -race ./...'
priority: 40
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
created_at: 2026-12-26T19:03:27.580896075Z
updated_at: 2026-12-26T19:16:57.825547955Z
completed_at: null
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
