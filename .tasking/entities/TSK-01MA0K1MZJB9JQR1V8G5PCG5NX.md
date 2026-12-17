---
schema: 1
id: TSK-01MA0K1MZJB9JQR1V8G5PCG5NX
kind: task
title: Гарантировать и проверять schema_version проектного конфига
priority: 30
parent: STO-01MA0JRNJHZABAPDS3A8K3K0Z2
created_at: 2026-12-16T23:29:50.5788836Z
updated_at: 2026-12-17T14:15:44.601567467Z
completed_at: 2026-12-17T14:15:44.601567467Z
deleted_at: null
---

config.Save(ScopeProject) не гарантирует schema_version в проектном конфиге (config.go:98-113 merge patch в пустую карту отсутствующего файла → запись без версии), загрузчик не проверяет версию схемы проектной конфигурации (applyFileChecked config.go:184-199 проверяет только секреты) — файл с неизвестной/будущей версией принимается молча. Сравни: tasking init пишет schema_version: 1 атомарно (storage/init.go:28). Добавлять schema_version при записи проектного слоя и валидировать версию при чтении (issue на неизвестную версию). Полное доказательство в дочернем баге.
