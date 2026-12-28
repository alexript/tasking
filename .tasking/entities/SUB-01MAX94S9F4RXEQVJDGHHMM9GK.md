---
schema: 1
id: SUB-01MAX94S9F4RXEQVJDGHHMM9GK
kind: subtask
title: Проверить общий reload через MCP, CLI и конкурентные вызовы
priority: 40
parent: TSK-01MAVE2W9AJVTH4552HJST679V
created_at: 2026-12-28T02:54:46.063762164Z
updated_at: 2026-12-28T02:54:46.063762164Z
completed_at: null
reopened_at: null
deleted_at: null
---

Проверить и при необходимости укрепить интеграционные тесты: MCP logic reload и CLI используют общий application service, свежие слои доступны после перезагрузки, конкурентные reload/eval безопасны под race.

<!-- tasking-decompose:fingerprint=94b0064ddf3ecf6e2e04863bcad448c08be8b768b2d30b50646f05bc274ea014:index=0 -->
