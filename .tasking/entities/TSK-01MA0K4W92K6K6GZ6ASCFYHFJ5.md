---
schema: 1
id: TSK-01MA0K4W92K6K6GZ6ASCFYHFJ5
kind: task
title: Добавить подсказку init для режима mcp и doctor
priority: 15
parent: STO-01MA0JS53GWEX2ZHKZ7FCWYAJM
created_at: 2026-12-16T23:31:36.3545456Z
updated_at: 2026-12-17T14:15:44.601567467Z
completed_at: 2026-12-17T14:15:44.601567467Z
deleted_at: null
---

PLAN 3.2: обычный запуск без хранилища предлагает инициализацию. Режим tui добавляет «run 'tasking init'» (main.go:60-61), но tasking mcp возвращает сырую ошибку «tasking storage is not initialized: …» (main.go:75-79) без подсказки. Унифицировать подсказку для всех режимов; тест. Полное доказательство в дочернем баге.
