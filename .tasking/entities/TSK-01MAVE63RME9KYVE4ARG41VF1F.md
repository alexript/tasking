---
schema: 1
id: TSK-01MAVE63RME9KYVE4ARG41VF1F
kind: task
title: 'CLI: tasking logic validate с ненулевым кодом выхода'
priority: 30
parent: STO-01MARJ794DH6S2H1ZVM5QBPK2E
depends_on:
    - TSK-01MAVE63EZKTBW7VZPSVFMMQX5
created_at: 2026-12-27T09:44:23.572028232Z
updated_at: 2026-12-27T09:46:06.3072947Z
completed_at: null
reopened_at: null
deleted_at: null
---

`tasking logic validate`: парсинг всех слоёв выбранным интерпретатором и проверка контрактов hook-точек; ошибки с файлом, позицией и причиной в stderr, ненулевой код выхода. Диагностика согласована с TUI и MCP (общий application service). Часть истории STO-01MARJ794DH6S2H1ZVM5QBPK2E.
