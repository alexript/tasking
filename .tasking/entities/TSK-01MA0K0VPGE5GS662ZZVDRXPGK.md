---
schema: 1
id: TSK-01MA0K0VPGE5GS662ZZVDRXPGK
kind: task
title: Устранить побочные эффекты LockProject
priority: 30
parent: STO-01MA0JRGQVQNH48FJ1YBSAMB46
created_at: 2026-12-16T23:29:24.6883698Z
updated_at: 2026-12-17T14:15:44.601567467Z
completed_at: 2026-12-17T14:15:44.601567467Z
deleted_at: null
---

internal/storage/lock.go:18-23: MkdirAll создаёт каталог хранилища даже для неинициализированного проекта (маскирует ErrNotInitialized), файл .tasking/.lock после Unlock никогда не удаляется и остаётся untracked-мусором в git. Разделить захват lock от проверки инициализации (или проверять инициализацию до lock), удалять lock-файл при разблокировке (best-effort), не коммитить .lock (проверить .gitignore). Полное доказательство в дочернем баге.
