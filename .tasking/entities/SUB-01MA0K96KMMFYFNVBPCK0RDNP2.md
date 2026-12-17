---
schema: 1
id: SUB-01MA0K96KMMFYFNVBPCK0RDNP2
kind: subtask
title: Добавить двухпроцессный тест блокировки
priority: 25
parent: TSK-01MA0K0HJATYSNQ2M583HX7HQE
created_at: 2026-12-16T23:33:58.0049386Z
updated_at: 2026-12-17T08:31:21.076043182Z
completed_at: 2026-12-17T08:31:21.076043182Z
deleted_at: null
---

Подзадача усиления тестов блокировки: реальный тест двух ОС-процессов (go test + дочерний процесс, второй захватывает lock и должен ждать/отказаться) вместо двух Flock-хендлов в одном процессе (atomic_test.go:91-115).
