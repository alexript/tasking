---
schema: 1
id: TSK-01MA4RPG9C03XQFS3CPGDPAKJC
kind: task
title: Документация и стандартные проверки
priority: 900
parent: STO-01MA4RJVAM2KD4FRC6PYYXWC3D
created_at: 2026-12-18T14:25:34.508879246Z
updated_at: 2026-12-18T15:19:36.877620969Z
completed_at: null
deleted_at: null
---

Обновить PLAN.md архитектурным решением related_to и алгоритмом похожести, README.md — четырьмя tools, примерами JSON, defaults, score/reasons и отличием related_to от depends_on. Выполнить gofmt, go test ./..., go test -race ./..., go vet ./..., go build . и coverage-проверку с приоритетом domain/storage/query/service/protocol.
