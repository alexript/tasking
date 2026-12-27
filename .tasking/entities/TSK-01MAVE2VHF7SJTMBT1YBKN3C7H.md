---
schema: 1
id: TSK-01MAVE2VHF7SJTMBT1YBKN3C7H
kind: task
title: Безопасное поведение при ошибках перезагрузки
priority: 20
parent: STO-01MARJ6G9TBZZAPYH8RBYGHFZE
depends_on:
    - TSK-01MAVE2V6DV4TQSHN3GJ8X1Q0E
result: 'Безопасная перезагрузка реализована (коммит 762a5ab). logic.Reloader сериализует сборки через reloadMu и атомарно публикует только чистую сборку. При ошибке повторной загрузки обновляются только load-issues: прежние engine, loaded sources, active hooks и runtime-диагностика остаются активными; Reloader.Reload сообщает, заменён ли engine. Начальная загрузка без прежнего engine сохраняет пропуск broken-файлов и работу исправных нижних слоёв. После исправления источника повторная загрузка атомарно меняет движок и очищает старые runtime-записи. TestReloaderRefreshesIssues проверяет сохранение указателя и прежнего определения, TestReloadLogicFailureKeepsEngineAndRuntimeDiagnostics — прежние определения, layer report и runtime+load журнал с очисткой после исправления, TestReloaderConcurrentReloadsAndEvaluations — конкурентные перезагрузки и вызовы под race-detector. Документация и план обновлены. Проверки go test ./..., go test -race ./..., go vet ./..., go build . прошли.'
created_at: 2026-12-27T09:42:36.847780924Z
updated_at: 2026-12-27T18:52:50.22581428Z
completed_at: 2026-12-27T18:52:50.22581428Z
reopened_at: null
deleted_at: null
---

При ошибке перезагрузки продолжает действовать предыдущий согласованный набор исходников; ошибки видны в диагностике, повторная попытка возможна без перезапуска. Race-тесты конкурентных перезагрузок. Часть истории STO-01MARJ6G9TBZZAPYH8RBYGHFZE.
