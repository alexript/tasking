---
schema: 1
id: SUB-01MAH4TQMGFT324AY797NQVVGS
kind: subtask
title: Документация и стандартные проверки
priority: 140
parent: TSK-01MA4RBTBB1Q35BM4E3JDPWTC3
depends_on:
    - SUB-01MAH4TQMG5PAQW24TNARA07V7
    - SUB-01MAH4TQMGWAYMA699CDYZE47Y
result: 'Коммит 76cc5b1. PLAN-документ (DOC-01MAC8TJ9VF5KXW9BJE899823Z): §6.5 дополнен реестром связей ux.References с версиями и report history, экраном связей (v), переходами и read-only просмотрщиком отчёта, пометками archived/missing; §6.5 редактор — предупреждения целостности связей перед записью и последствия архивации; §7.4 — fallback LoadPersona/LoadScenario в архив с теми же проверками версий. README.md: абзац про U-браузер дополнен связями, экраном связей, предупреждениями Save/Archive и архивным fallback. Проверки: gofmt (app.go неформатирован до работ, не трогался), go build ok, go vet ./... чисто, go test ./... ok, go test -race ux+service+tui ok, coverage 83.5% (минимум 60%).'
created_at: 2026-12-23T09:48:29.200035566Z
updated_at: 2026-12-23T10:36:38.600879162Z
completed_at: 2026-12-23T10:36:38.600879162Z
reopened_at: null
deleted_at: null
---

Обновить PLAN.md (модель связей UX-ресурсов) и README.md (browser связей), выполнить gofmt, go test ./..., go test -race ./..., go vet ./..., go build . и coverage-проверку.

<!-- tasking-decompose:fingerprint=ec44d68a96e7c3324e75201656b09dfae5e1e0834fe173d1c635c758bb492391:index=4 -->
