---
schema: 1
id: SUB-01MAN6XF3JK5DQQWPQ101E8SB5
kind: subtask
title: Добавить stdio MCP сквозной тест декомпозиции
priority: 800
parent: TSK-01MA4SS7F4VC4XV54JC2Q18C9V
depends_on:
    - SUB-01MAN6XF3JH2X7GNHC35SYHK0E
result: 'Добавлен сквозной stdio MCP-тест декомпозиции: поиск сложной задачи, планирование, dry-run, атомарное применение, повтор без дублей, дерево, ready/pick_work и отклонение устаревшей версии без записи. Проверки go test ./..., go vet ./... и go build . прошли. Коммит 144822d.'
created_at: 2026-12-24T23:41:53.6508141Z
updated_at: 2026-12-25T00:12:22.1727408Z
completed_at: 2026-12-25T00:12:22.1727408Z
reopened_at: null
deleted_at: null
---

Через заново собранный бинарник выполнить find_complex → plan → dry run → редактирование плана → apply → verify tree/dependencies/ready/pick_work → no-op и stale conflict; stdout только JSON-RPC.

<!-- tasking-decompose:fingerprint=1a3b6eaf95202d9514ace53195130b902cb6a5bc83a0103e03350cfb7a367001:index=1 -->
