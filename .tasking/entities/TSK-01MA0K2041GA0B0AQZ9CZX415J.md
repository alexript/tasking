---
schema: 1
id: TSK-01MA0K2041GA0B0AQZ9CZX415J
kind: task
title: Усилить тесты упорядочения XDG_CONFIG_DIRS
priority: 35
parent: STO-01MA0JRNJHZABAPDS3A8K3K0Z2
created_at: 2026-12-16T23:30:01.9856244Z
updated_at: 2026-12-17T14:15:44.601567467Z
completed_at: 2026-12-17T14:15:44.601567467Z
deleted_at: null
---

PLAN 4 слой 2: XDG_CONFIG_DIRS — от менее к более приоритетным. Код корректен (config.go:62 обратный обход; theme/load.go:112-115 разворот), но упорядочение нескольких каталогов не покрыто тестами: в config_test.go:159-163 один системный каталог, theme_test.go:55-87 не различает high/low (побеждает user в обоих порядках, инверсия не была бы обнаружена). Добавить тест с двумя каталогами XDG_CONFIG_DIRS и различающим ассертом в config и theme.
