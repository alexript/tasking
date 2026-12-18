---
schema: 1
id: TSK-01MA58WSR735ZXMC5GBBGMTCJ7
kind: task
title: Устранить оставшиеся сбои тестов на Windows
priority: 0
parent: STO-01MA4V97N97WKPB94X0J9DTBBE
created_at: 2026-12-18T19:08:38.023355Z
updated_at: 2026-12-18T19:08:45.1246587Z
completed_at: 2026-12-18T19:08:45.1246587Z
deleted_at: null
---

Группирует исправления пяти оставшихся первопричин: блокировку `commondir`, гонку watcher, проверку ACP-пути, изоляцию Git-подписи и нестабильный debounce-тест. Все баги создаются до завершения, чтобы родительская задача не закрывалась после первого завершённого потомка.
