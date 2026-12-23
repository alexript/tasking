---
schema: 1
id: BUG-01MAJ199JMAC5HC8SQFJ6P12P8
kind: bug
title: 'Windows: regression watcher тест падает на rename при полном прогоне пакета'
priority: 20
parent: TSK-01MA4VC5KN3QS3BFGK8TB3R00V
created_at: 2026-12-23T18:05:46.4526735Z
updated_at: 2026-12-23T18:05:46.4526735Z
completed_at: null
reopened_at: null
deleted_at: null
---

Обнаружено 2026-12-23 при выполнении SUB-01MAJ0EH9S2YKP502777XPV3KW на windows/arm64.

Команды `go test ./...` (два последовательных прогона) и `go test ./internal/tui -count=1` стабильно падают в `TestExternalRegressionRunWatcherUpdatesOutcome` на `regressions_watch_test.go:197`: `external.RecordRegressionRun` не может заменить `.tasking/regressions/runs/RRN-*.md` через rename временного `.tasking-*.tmp`; Windows сообщает `The process cannot access the file because it is being used by another process`.

При этом `go test ./internal/tui -run '^TestExternalRegressionRunWatcherUpdatesOutcome$' -count=1` проходит. Ошибка воспроизводится и без параллельных внешних Go-процессов, поэтому вероятно взаимодействие с другими тестами/активным watcher внутри пакета либо гонка закрытия файла.

Влияние: обязательная полная проверка `go test ./...` красная на native Windows и блокирует фиксацию независимых TUI-изменений. Нужно установить держателя файла, устранить гонку/утечку watcher или handle и сделать полный прогон пакета стабильным.
