---
schema: 1
id: TSK-01MAVE64RW2BS93V3HNRQWZK5F
kind: task
title: Локализация строк экранов логики через localetl
priority: 20
parent: STO-01MARJ79FYR52GKWAGR06G5X29
depends_on:
    - TSK-01MAVE64F5AHB2S9T79Q01DA05
result: 'Локализация экранов логики подтверждена без дополнительного изменения кода. Строки просмотрщика, редактора, диагностики и справочника добавлены через localetl в предыдущих задачах, в том числе коммиты 9359118 (диагностика), 9b60b1e (справочник примитивов) и 0ad6d27 (CLI/справка). en-US и ru-RU присутствуют; остальные 7 локалей также заполнены. Финальная проверка: `go run ./cmd/localetl validate` — OK: 9 locales, 806 keys each; `go run ./cmd/localetl missing` — no missing keys. Рабочее дерево чистое.'
created_at: 2026-12-27T09:44:24.604011347Z
updated_at: 2026-12-27T19:33:26.246342881Z
completed_at: 2026-12-27T19:33:26.246342881Z
reopened_at: null
deleted_at: null
---

Все новые строки интерфейса экранов логики добавлены через localetl для en-US и ru-RU; `go run ./cmd/localetl validate` проходит. Часть истории STO-01MARJ79FYR52GKWAGR06G5X29.
