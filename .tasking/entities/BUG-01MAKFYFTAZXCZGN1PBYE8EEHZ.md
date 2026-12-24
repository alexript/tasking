---
schema: 1
id: BUG-01MAKFYFTAZXCZGN1PBYE8EEHZ
kind: bug
title: Watcher теряет события создания каталогов ресурсов (race регистрации watch)
priority: 520
parent: TSK-01MA4VC5KN3QS3BFGK8TB3R00V
created_at: 2026-12-24T07:41:15.466441835Z
updated_at: 2026-12-24T07:47:07.650511837Z
completed_at: null
reopened_at: null
deleted_at: null
---

Проявление: интеграционные тесты TestExternalRegressionRunWatcherUpdatesOutcome и TestExternalRegressionPlanWatcherUpdatesScreens (internal/tui/regressions_watch_test.go) периодически падают под нагрузкой («did not refresh…»); воспроизводимость ~2-3 из 8 при параллельном go test, race detector чист — это race планирования, а не гонка данных.

Диагностика (временная инструментация internal/storage/watch.go): в падающем прогоне watcher получил ровно одно fsnotify-событие CREATE .tasking/regressions и далее ничего: CREATE .tasking/regressions/runs не пришёл, run-файл не увиден, outcome остаётся «not run» до таймаута.

Причина: каталоги ресурсов .tasking/regressions/plans и .../runs могут не существовать на старте WatchProjectOptions; watchMissingAncestor регистрирует только ближайший существующий предок (.tasking). Когда создаётся .tasking/regressions, его Create-обработчик (handleResourceEvent) вызывает filesystem.Add(event.Name) и addResourceTree — но подкаталог runs может быть создан записывающей стороной РАНЬШЕ, чем обработчик события зарегистрирует каталог regressions в inotify. Тогда mkdir(runs) и запись run-файла происходят в неотслеживаемом каталоге, и событие теряется навсегда (emitExisting в этот момент читает ещё пустой каталог; повторного сканирования нет). В проде это значит: свежий проект без регрессий может навсегда не получать watcher-события планов/запусков до перезапуска.

Временное смягчение (сделано в этой сессии): TUI-тесты в startRegressionWatcher теперь предварительно создают .tasking/regressions/plans и runs до старта watcher'а, так что TUI-интеграция больше не спотыкается о race регистрации. Сам race в storage-слое остаётся.

Предлагаемое направление исправления: при обработке dir-Create под корнями ресурсов ставить путь каталога в pending с debounce; при срабатывании таймера для каталога выполнять filesystem.Add + addResourceTree + emitExisting (повторное сканирование), закрывая окно между Create-событием и регистрацией watch. Добавить storage-тест на порядок: watcher стартует до создания каталогов; запись плана/run сразу после создания каталогов (TUI-хелпер больше это не покрывает).
