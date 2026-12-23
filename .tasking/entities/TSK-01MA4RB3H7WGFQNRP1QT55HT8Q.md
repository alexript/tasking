---
schema: 1
id: TSK-01MA4RB3H7WGFQNRP1QT55HT8Q
kind: task
title: Browser и просмотр baseline
priority: 500
parent: STO-01MA4R6GAKG3XFHEJD1H62EJ9Y
result: 'Коммит 4ef52e5: браузер показывает baseline один раз на stable name (md-близнец скрыт при наличии json), превью baseline — структурированное (source report, persona/scenario, versions scenario/fixture/rules, дата, goal, наличие snapshots), Enter открывает read-only просмотр (internal/tui/ux_baseline.go): summary, criteria со статусами и evidence, findings по severity/fingerprint с expected/actual/impact/suggestion/evidence, evidence с artifact-путями и sha256, метрики (steps/returns/deadlocks/rule findings — ux.ReportMetrics, общие с MCP compare), хэши json/md, связанные отчёты и базлайны; навигация: p — форма персоны, s — форма сценария, b — следующий базлайн того же сценария, Esc — возврат в браузер. Absolute paths не раскрываются. Сервис: LoadUXBaseline; ux: BaselineResourcePath/BaselineDirectory, ReportMetrics. l10n: 34 новых ключа во всех 9 локалях через localetl, validate пройден. Тесты: ux metrics, TUI preview/detail/навигация/broken baseline/related; go test ./..., -race, vet, build, coverage 83.5%.'
created_at: 2026-12-18T14:19:20.999899114Z
updated_at: 2026-12-23T08:46:33.427821207Z
completed_at: 2026-12-23T08:46:33.427821207Z
reopened_at: null
deleted_at: null
---

Показывать baselines по stable name с source report, scenario/fixture/rules versions, датой и наличием snapshots. Детальный просмотр включает goal, criteria со статусами и evidence, findings по fingerprint/severity, metrics и hashes; содержимое findings/evidence доступно read-only, с навигацией к связанным отчётам без раскрытия абсолютных путей в сериализованный baseline.
