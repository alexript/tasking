---
schema: 1
id: TSK-01MA4RPG9C03XQFS3CPGDPAKJC
kind: task
title: Документация и стандартные проверки
priority: 900
parent: STO-01MA4RJVAM2KD4FRC6PYYXWC3D
related_to:
    - TSK-01MA4SS7HHM5164ZEYZCYRHEFB
created_at: 2026-12-18T14:25:34.508879246Z
updated_at: 2026-12-25T02:42:18.0701696Z
completed_at: 2026-12-25T02:42:18.0701696Z
reopened_at: null
deleted_at: null
---

Обновить PLAN.md архитектурным решением related_to и алгоритмом похожести, README.md — четырьмя tools, примерами JSON, defaults, score/reasons и отличием related_to от depends_on. Выполнить gofmt, go test ./..., go test -race ./..., go vet ./..., go build . и coverage-проверку с приоритетом domain/storage/query/service/protocol.
