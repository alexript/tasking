---
schema: 1
id: SUB-01MAH4TQMGAN3EE66Q6Y9N73NC
kind: subtask
title: Реестр связей UX-ресурсов в internal/ux
priority: 100
parent: TSK-01MA4RBTBB1Q35BM4E3JDPWTC3
result: 'Коммит d097323: добавлен internal/ux/references.go — доменный реестр связей UX-ресурсов. BuildReferences(baselines []BaselineSource, reports []ListedReport) строит References: inbound Usages(kind, id) для persona/scenario (baselines по имени, затем reports по ID, с версиями scenario@N/fixture/rules, ReportID, ReplayOf), Baseline(name)/Report(id) — outbound-вид, BaselinesUsingReport, ReplaysOfReport, BaselineNames/ReportIDs. Дубликаты baseline-имён и отчётов пропускаются (побеждает первая запись), читаемые идут раньше нечитаемых; nil-безопасные лукапы. Сервисный конструктор Service.UXReferences() в internal/service/ux.go грузит baselines (.json) через ListUXResources(false)+BaselineStore.Load, пропуская нечитаемые, и склеивает с ListUXReports. Тесты: internal/ux/references_test.go (порядок, версии, replay, dedup, nil) и internal/service/ux_references_test.go (битый baseline.json пропускается). go test ./... ok, -race ux/service ok, vet ok, build ok; gofmt чист (app.go неформатирован до этого, не менялся).'
created_at: 2026-12-23T09:48:29.200035566Z
updated_at: 2026-12-23T09:54:44.624521268Z
completed_at: 2026-12-23T09:54:44.624521268Z
reopened_at: null
deleted_at: null
---

internal/ux: единая функция расчёта связей — для каждой persona/scenario ссылки из baselines и report history (XDG runs) с версиями (scenario@N, fixture, rules); для baseline — persona, scenario@version, source report; для report — persona, scenario@version, replay-of, ссылающиеся baselines; детерминированный порядок, unit-тесты.

<!-- tasking-decompose:fingerprint=ec44d68a96e7c3324e75201656b09dfae5e1e0834fe173d1c635c758bb492391:index=0 -->
