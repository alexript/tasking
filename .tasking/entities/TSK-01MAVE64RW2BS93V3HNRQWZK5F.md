---
schema: 1
id: TSK-01MAVE64RW2BS93V3HNRQWZK5F
kind: task
title: Локализация строк экранов логики через localetl
priority: 20
parent: STO-01MARJ79FYR52GKWAGR06G5X29
depends_on:
    - TSK-01MAVE64F5AHB2S9T79Q01DA05
created_at: 2026-12-27T09:44:24.604011347Z
updated_at: 2026-12-27T09:46:28.311676517Z
completed_at: null
reopened_at: null
deleted_at: null
---

Все новые строки интерфейса экранов логики добавлены через localetl для en-US и ru-RU; `go run ./cmd/localetl validate` проходит. Часть истории STO-01MARJ79FYR52GKWAGR06G5X29.
