---
schema: 1
id: SUB-01MANA3NF7HNZ48Y3K2TYD7SGQ
kind: subtask
title: Проверить ChangeSet регрессий для Git auto-commit
priority: 770
parent: TSK-01MA4VD07N0VSTKYJ6V8QHGJ0G
depends_on:
    - SUB-01MANA3NF7M4STCKMXM2E759ED
result: Добавлен сквозной service-тест Git auto-commit для regression_plan_create/update/delete/restore и regression_run_record. Проверены operation, единственный canonical path, regular mode, Markdown content, мягкое удаление, отсутствие коммитов при no-op и read-only операциях. Полный go test ./..., go vet ./... и go build . прошли. Коммит c08aad1.
created_at: 2026-12-25T00:37:42.503351Z
updated_at: 2026-12-25T01:03:34.7131111Z
completed_at: 2026-12-25T01:03:34.7131111Z
reopened_at: null
deleted_at: null
---

Проверить ChangeSet операций с регрессионными планами и запусками для Git auto-commit.

<!-- tasking-decompose:fingerprint=6ea91cd8ad47619b4529e5b1ce8651908751ba3fd85269150ac62e383b925a61:index=3 -->
