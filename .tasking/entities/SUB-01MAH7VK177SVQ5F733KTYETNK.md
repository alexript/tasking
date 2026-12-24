---
schema: 1
id: SUB-01MAH7VK177SVQ5F733KTYETNK
kind: subtask
title: 'Удалённые планы: include deleted и restore в браузере'
priority: 510
parent: TSK-01MA4VC5C3SCS78DX8HRR12KDZ
depends_on:
    - SUB-01MAH7VK175G31G2KQQGVX1XZP
result: |-
    Реализовано (коммит 2cf0333): в браузере регрессионных планов клавиша v переключает include deleted — удалённые планы показываются с маркером [deleted] и баннером удаления в preview; клавиша u восстанавливает выбранный удалённый план через RestoreRegressionPlan с ожидаемой версией, после restore план снова виден в списке активных (общий helper restorePlan с viewer'ом). Подсказка футера переключается между базовой и restore-вариантами; l10n (tui.regression_plan_hint обновлён, tui.regression_plan_hint_deleted добавлен во все 9 локалей, localetl validate OK); README описывает v/u. Тесты SimulationScreen: TestRegressionBrowserIncludeDeletedToggle и TestRegressionBrowserRestoreDeletedPlan. Проверки: gofmt, go test ./..., go test -race ./..., go vet, go build, покрытие tui 83.7% (мин. 60%).

    В процессе обнаружен прехедящий race в storage/watch.go — watcher теряет события создания каталогов ресурсов, если каталоги создаются после старта (зафиксирован BUG-01MAKFYFTAZXCZGN1PBYE8EEHZ); TUI watch-тесты стабилизированы предварительным созданием каталогов regressions.
created_at: 2026-12-23T10:41:22.983744202Z
updated_at: 2026-12-24T07:47:21.903728624Z
completed_at: 2026-12-24T07:47:21.903728624Z
reopened_at: null
deleted_at: null
---

В браузере регрессионных планов добавить переключатель include deleted и действие restore выбранного удалённого плана (через RestoreRegressionPlan с ожидаемой версией); после restore план снова виден в списке активных. Тесты на включение удалённых и restore.

<!-- tasking-decompose:fingerprint=b955d968e1e9f5b7285938ee8beab4d50e7b2f072b6fbd8d237d3b62e61d323d:index=1 -->
