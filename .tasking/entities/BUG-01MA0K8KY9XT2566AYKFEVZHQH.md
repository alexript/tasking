---
schema: 1
id: BUG-01MA0K8KY9XT2566AYKFEVZHQH
kind: bug
title: Выход из приложения не завершает агентский процесс
priority: 35
parent: TSK-01MA0K3V3MPJVE77DX964X4GP5
created_at: 2026-12-16T23:33:38.8892161Z
updated_at: 2026-12-17T10:55:23.518007294Z
completed_at: 2026-12-17T10:55:23.518007294Z
deleted_at: null
---

app.go:149-157 Run: только watcher.Close и state.Save; AgentScreen.cancel/close не вызываются — дочерний процесс агента остаётся (полагается на разрыв пайпов при выходе процесса TUI), сценарий 8.2 «корректно завершить процесс» работает только через Esc на агентском экране.
