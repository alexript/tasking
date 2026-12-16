---
schema: 1
id: TSK-01MA0K0HJATYSNQ2M583HX7HQE
kind: task
title: Усилить тесты блокировки проекта
priority: 25
parent: STO-01MA0JRGQVQNH48FJ1YBSAMB46
created_at: 2026-12-16T23:29:14.3142713Z
updated_at: 2026-12-16T23:29:14.3142713Z
completed_at: null
deleted_at: null
---

Усилить тесты межпроцессной блокировки (PLAN 3.1, 10): текущий TestProjectLockExcludesCompetingWriter (atomic_test.go:91-115) захватывает два Flock-хендла в одном процессе. Реальный сценарий двух ОС-процессов не покрывается.
