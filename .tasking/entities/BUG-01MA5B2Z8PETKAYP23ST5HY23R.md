---
schema: 1
id: BUG-01MA5B2Z8PETKAYP23ST5HY23R
kind: bug
title: Out-of-order применение внешних событий при равных UpdatedAt
priority: 10
parent: TSK-01MA5B2RF2D702N2GMDX2BTHT6
created_at: 2026-12-18T19:46:57.430572064Z
updated_at: 2026-12-18T19:46:57.430572064Z
completed_at: null
deleted_at: null
---

`ApplyExternal` сравнивает внешние события только по `UpdatedAt` (internal/service/external.go:30): при совпадении меток времени возможно применение более старой версии поверх более новой; fsnotify не гарантирует порядок и доставку событий, поэтому индекс может разойтись с диском без признака ошибки. Исправление отслеживается задачей TSK-01MA5B2RF2D702N2GMDX2BTHT6.
