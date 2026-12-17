---
schema: 1
id: TSK-01MA0JZD64CP607AZD0J8838G4
kind: task
title: Передавать эффективную конфигурацию MCP-серверу через общий загрузчик
priority: 35
parent: STO-01MA0JXYX8H8JYAJ7WDHGSBN4H
created_at: 2026-12-16T23:28:37.0609724Z
updated_at: 2026-12-17T10:23:00.471678121Z
completed_at: 2026-12-17T10:23:00.471678121Z
deleted_at: null
---

PLAN 4: TUI, MCP и ACP получают одинаковую эффективную конфигурацию через общий загрузчик. cmd/tasking/main.go:80 создаёт mcpserver.New(entityService, version) без конфига; internal/mcpserver не импортирует config. Сейчас у MCP нет конфигурационно-зависимого поведения, поэтому отклонение архитектурное: подключить общий загрузчик (включая CLI-слой) к MCP-режиму для единообразия и готовности к конфигурационным настройкам сервера.
