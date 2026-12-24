---
schema: 1
id: BUG-01MAKFYFTAZXCZGN1PBYE8EEHZ
kind: bug
title: Watcher теряет события создания каталогов ресурсов (race регистрации watch)
priority: 520
parent: TSK-01MA4VC5KN3QS3BFGK8TB3R00V
created_at: 2026-12-24T07:41:15.466441835Z
updated_at: 2026-12-24T07:41:15.466441835Z
completed_at: null
reopened_at: null
deleted_at: null
---

Проявление: интеграционный тест TestExternalRegressionRunWatcherUpdatesOutcome (internal/tui/regressions_watch_test.go) периодически падает под нагрузкой («external run record did not refresh the outcome column»); воспроизводимость ~2-3 из 8 при параллельном go test, baseline без изменений кода не падал, race detector чист — это race планирования, а не гонка данных.

Диагностика (инструментация internal/storage/watch.go): в падающем прогоне watcher получил ровно одно fsnotify-событие CREATE .tasking/regressions и далее ничего: событие CREATE .tasking/regressions/runs не пришло, run-файл не увиден, outcome остаётся «not run» до таймаута.

Причина: каталоги ресурсов .tasking/regressions/plans и .../runs могут не существовать на старте WatchProjectOptions; watchMissingAncestor регистрирует только ближайший существующий предок (.tasking). Когда создается .tasking/regressions, его Create-обработчик (handleResourceEvent) вызывает filesystem.Add(event.Name) и addResourceTree — но подкаталог runs может быть создан записывающей стороной РАНЬШЕ, чем обработчик событие зарегистрирует каталог regressions в inotify. Тогда mkdir(runs) и запись run-файла происходят в неотслеживаемом каталоге, событие теряется навсегда (emitExisting читает пустой на тот момент каталог; повторного сканирования нет). В проде это значит: свежий проект без регрессий может навсегда не получать watcher-события планов/запусков до перезапуска.

Предлагаемое направление исправления: при обработке dir-Create под корнями ресурсов ставить путь каталога в pending с debounce; при срабатывании таймера для каталога выполнять filesystem.Add + addResourceTree + emitExisting (повторное сканирование), закрывая окно между Create-событием и регистрацией watch. Добавить тесты на порядок: watcher стартует до создания каталогов; запись плана/run сразу после создания каталогов.

Обнаружено при выполнении SUB-01MAH7VK177SVQ5F733KTYETNK (go test ./... под параллельной нагрузкой).
