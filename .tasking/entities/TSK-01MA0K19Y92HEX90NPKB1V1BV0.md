---
schema: 1
id: TSK-01MA0K19Y92HEX90NPKB1V1BV0
kind: task
title: Подключить CLI-слой конфигурации к production-путям
priority: 10
parent: STO-01MA0JRNJHZABAPDS3A8K3K0Z2
created_at: 2026-12-16T23:29:39.2734196Z
updated_at: 2026-12-17T07:07:27.562608486Z
completed_at: 2026-12-17T07:07:27.562608486Z
deleted_at: null
---

PLAN 4 слой 5 и готовность этапа 1 «CLI-флаги имеют более высокий приоритет для текущего запуска». config.LoadOptions.CLI не заполняется ни в одном production-пути: cmd/tasking/main.go:39 имеет единственный флаг --root (не конфигурационный), TUI вызывает config.Load без CLI (tui/app.go:51), config-флагов (тема, nerdfont и т.п.) не существует; LoadOptions.CLI/Session используются только в тестах (config_test.go:25-29, stage1_test.go:68). Добавить конфигурационные CLI-флаги и прокинуть слой во все режимы запуска (TUI/MCP/doctor), тест приоритета CLI над проектным слоем.
