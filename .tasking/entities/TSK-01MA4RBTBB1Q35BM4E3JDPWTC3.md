---
schema: 1
id: TSK-01MA4RBTBB1Q35BM4E3JDPWTC3
kind: task
title: Связи и целостность UX-ресурсов
priority: 500
parent: STO-01MA4R6GCCTT58YTKC3GW52T1G
result: 'Завершено пятью коммитами: d097323 — доменный реестр связей internal/ux/references.go (Usages/Baseline/Report/BaselinesUsingReport/ReplaysOfReport + Service.UXReferences); 0f82596 — fallback LoadPersona/LoadScenario в .tasking/ux/archive (активный приоритетен, валидация без ослаблений, replay и baseline из старых отчётов работают после архивации); b8c1a58 — браузер связей в TUI: preview с версиями и report history, экран связей по v, переходы к baseline/формам/новому read-only просмотрщику отчётов, archived/missing пометки, l10n в 9 локалях; 6542bd9 — предупреждения целостности перед Save (переименование, версии сценария/fixture, расходящиеся с закреплёнными) и перед Archive (сводка последствий), confirm-модалы в формах и заголовке diff-подтверждения редактора; 76cc5b1 — документация PLAN/README. Полные проверки: gofmt, go test ./..., -race (ux/service/tui), vet, build, coverage 83.5% ≥ 60%.'
created_at: 2026-12-18T14:19:44.363170865Z
updated_at: 2026-12-23T10:36:49.379305689Z
completed_at: 2026-12-23T10:36:38.600986764Z
reopened_at: null
deleted_at: null
---

Построить reference view между skill, personas, scenarios, baselines и report history: какие версии используются и где ресурс применяется. При Save/Archive показывать broken references и несовместимые версии до записи; переходы открывают нужный ресурс с возвратом контекста, archived resources остаются читаемыми для старых baselines.
