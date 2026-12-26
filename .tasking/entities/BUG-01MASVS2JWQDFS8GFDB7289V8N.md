---
schema: 1
id: BUG-01MASVS2JWQDFS8GFDB7289V8N
kind: bug
title: 'Flaky DATA RACE: tview Box.SetRect из Flex.Draw при полном go test -race ./...'
priority: 40
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
created_at: 2026-12-26T19:03:27.580896075Z
updated_at: 2026-12-26T19:03:27.580896075Z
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

## Что проверено

- Тот же бинарный состав: `go test -race ./internal/tui/` — чисто (89.8 с).
- Повторный полный `go test -race ./...` — чисто, EXIT=0, 0 гонок.
- Рефакторинг констант (commit 7cf3f11) не затрагивал ни одну горутину или draw-логику — гонка латентная, проявляется по таймингам.

## Влияние

Flaky-failure CI/локальных прогонов: полный race-прогон может нестабильно падать, перезапуск маскирует проблему. Конкретный тест-пакет и второй участник гонки (что пишет/читает SetRect-память параллельно с Flex.Draw) не зафиксированы — лог первого прогона был обрезан конвейером.

## Что сделать

- Воспроизвести с сохранением полного лога (`go test -race ./... > race.log 2>&1`, без `| head`), определить тест и вторую сторону гонки.
- Проверить, что мутации detailsPanel/панелей происходят только в UI event loop (QueueUpdateDraw), а чтение rect/текста из тестов — через синхронизированные пути.
