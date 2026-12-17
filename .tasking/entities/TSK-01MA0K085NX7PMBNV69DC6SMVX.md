---
schema: 1
id: TSK-01MA0K085NX7PMBNV69DC6SMVX
kind: task
title: Покрыть watcher хранилища unit-тестами
priority: 20
parent: STO-01MA0JRGQVQNH48FJ1YBSAMB46
created_at: 2026-12-16T23:29:04.6934042Z
updated_at: 2026-12-17T08:04:49.233115752Z
completed_at: 2026-12-17T08:04:49.233115752Z
deleted_at: null
---

PLAN 10: приоритетная группа покрытия — хранилище; целевое ~80%. WatchProject/run/emit/resetTimer/WatchEventID/Events/Close/ReadEntity — 0.0% покрытия (storage пакет 65.9%); таймерная логика debounce (watch.go:132-145 Stop/drain/Reset, watch.go:89-106 пересчёт pending) не покрыта ничем; интеграционный тест есть только в internal/tui/watch_test.go. Добавить unit-тесты watcher'а: debounce, pending, события Write/Create/Remove, Close; довести storage до цели ~80%.
