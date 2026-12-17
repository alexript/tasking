---
schema: 1
id: SUB-01MA0K9DC8WQDWQ8H0W5RHM3YD
kind: subtask
title: Добавить различающий ассерт порядка в theme-тесте
priority: 35
parent: TSK-01MA0K2041GA0B0AQZ9CZX415J
created_at: 2026-12-16T23:34:04.9368382Z
updated_at: 2026-12-17T10:57:24.772393623Z
completed_at: 2026-12-17T10:57:24.772393623Z
deleted_at: null
---

Подзадача тестов XDG_CONFIG_DIRS: в theme_test.go:55-87 различающий ассерт между high/low каталогами отсутствует (побеждает user в обоих порядках, инверсия high/low не была бы обнаружена). Добавить two-dirs тест в theme с ассертом порядка.
