---
schema: 1
id: SUB-01MANBMA94J0ENHXREC06TSJB2
kind: subtask
title: Добавить UX-сценарии регрессий
priority: 770
parent: TSK-01MA4VD09JY3QTTWR6CNEJQZRN
depends_on:
    - SUB-01MANBMA947TERH5NP2DB078RA
result: Добавлены regression-plan-newcomer и regression-plan-experienced с inline fixtures, validation/recovery или mixed outcomes, run history и resize. Newcomer начинает с 120x40 и переходит к 80x24, experienced — наоборот. Обе definition включены в проектный список, проходят strict validation и StartUXDriver/Snapshot на 120x40 и 80x24. Полный go test ./..., go vet ./... и go build . прошли. Коммит d4ab522.
created_at: 2026-12-25T01:04:16.6768983Z
updated_at: 2026-12-25T01:53:56.1896805Z
completed_at: 2026-12-25T01:53:56.1896805Z
reopened_at: null
deleted_at: null
---

Добавить изолированные UX-сценарии newcomer и experienced для 120x40 и 80x24.

<!-- tasking-decompose:fingerprint=72885527b08b4c2704918dd04c40a66cd2e732f59c6b7c9093b1cad9c4fe1fa1:index=3 -->
