---
schema: 1
id: TSK-01MA0JYR7K3BFF7TGJSHV2FDEY
kind: task
title: Предупреждать при невозможности передать MCP-конфиг агенту
priority: 30
parent: STO-01MA0JXYX8H8JYAJ7WDHGSBN4H
created_at: 2026-12-16T23:28:15.6033283Z
updated_at: 2026-12-17T14:15:44.601567467Z
completed_at: 2026-12-17T14:15:44.601567467Z
deleted_at: null
---

PLAN 8.2: агенту передаётся MCP-конфигурация с командой текущего исполняемого файла. internal/tui/agent.go:124-127 при ошибке os.Executable() молча оставляет пустой список MCP-серверов — агент запускается без tasking MCP, сценарий «операции через тот же MCP API, включая pick_work» тихо деградирует. Выводить предупреждение в Output агентского экрана (и в reason/статус) при невозможности построить MCP-конфигурацию; тест через SimulationScreen.
