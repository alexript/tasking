---
schema: 1
id: TSK-01MA0JWCFQVQTH20N250TVM52Q
kind: task
title: Добавить конкурентные тесты в internal/service
priority: 35
parent: STO-01MA0JS0HMXS1A6CCWCXNXVNJ4
created_at: 2026-12-16T23:26:58.0399615Z
updated_at: 2026-12-17T10:15:04.688184342Z
completed_at: 2026-12-17T10:15:04.688184342Z
deleted_at: null
---

В internal/service нет ни одного конкурентного теста (grep t.Go|WaitGroup по *_test.go — 0 совпадений). Конкурентность покрыта только интеграционным тестом MCP+TUI в mcpserver, который на Windows флаки (rename Access denied). Главный риск гонок — сочетание параллельных mutate, ApplyExternal и Search в одном процессе. Добавить тесты: параллельные мутации + внешние события + поисковые чтения; прогон с -race в CI (локально на windows/arm64 race недоступен).
