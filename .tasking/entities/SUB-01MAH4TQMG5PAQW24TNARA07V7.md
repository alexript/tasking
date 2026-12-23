---
schema: 1
id: SUB-01MAH4TQMG5PAQW24TNARA07V7
kind: subtask
title: Просмотр связей и переходы в TUI UX-браузере
priority: 120
parent: TSK-01MA4RBTBB1Q35BM4E3JDPWTC3
depends_on:
    - SUB-01MAH4TQMGAN3EE66Q6Y9N73NC
    - SUB-01MAH4TQMGBDCGXZ2ND13031FC
result: 'Коммит b8c1a58. TUI UX-браузер: preview связей строится на ux.References (Service.UXReferences) вместо старого baselineUsages — для persona/scenario: baselines и report runs с версиями «scenario@N · fixture N · rules N» и replay-of; для baseline: persona, scenario с версиями, source report, Replays. Клавиша v (кроме фильтра) открывает экран связей (internal/tui/ux_relations.go): список openable-записей — baseline (ShowUXBaseline), persona/scenario форма (архивная копия по пути из ListUXResources(true), маркер archived; отсутствующий ресурс помечен missing и даёт понятную ошибку), отчёты через новый read-only UXReportScreen (uxReportPreviewText, Esc возвращает к связям; отчёт-оверлей не закрывает список, baseline/формы возвращают в браузер с сохранённым выбором). Список-подвал обновлён (tui.ux_resources_footer), новые ключи l10n через localetl во всех 9 локалях (validate OK). Тесты ux_relations_test.go: переходы persona→baseline/report, baseline→архивная persona/сценарий/source/replay, ghost-персона missing, skill no-op; ux_resources_test.go прошёл без правок. go test ./... ok, vet ok, build ok, coverage 83.4%.'
created_at: 2026-12-23T09:48:29.200035566Z
updated_at: 2026-12-23T10:16:35.43756074Z
completed_at: 2026-12-23T10:16:35.43756074Z
reopened_at: null
deleted_at: null
---

UX-браузер: связи показывают версии (scenario@N, fixture, rules) и report history; переход из списка связей открывает связанный ресурс (baseline view, форма persona/scenario, просмотр отчёта) и возвращает контекст к исходному ресурсу; archived ресурсы читаемы.

<!-- tasking-decompose:fingerprint=ec44d68a96e7c3324e75201656b09dfae5e1e0834fe173d1c635c758bb492391:index=2 -->
