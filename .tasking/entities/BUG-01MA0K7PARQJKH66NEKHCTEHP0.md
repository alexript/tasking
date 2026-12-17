---
schema: 1
id: BUG-01MA0K7PARQJKH66NEKHCTEHP0
kind: bug
title: LockProject создаёт каталог и оставляет постоянный .lock
priority: 30
parent: TSK-01MA0K0VPGE5GS662ZZVDRXPGK
created_at: 2026-12-16T23:33:08.5680775Z
updated_at: 2026-12-17T09:48:08.825024851Z
completed_at: 2026-12-17T09:48:08.825024851Z
deleted_at: null
---

lock.go:18-23 LockProject: MkdirAll создаёт .tasking даже для неинициализированного проекта (маскирует ErrNotInitialized — например, doctor по опечатке пути создаст пустой каталог), .lock остаётся после Unlock навсегда (untracked-мусор в git). Проверить .gitignore на .tasking/.lock.
