---
schema: 1
id: TSK-01MA0K3V3MPJVE77DX964X4GP5
kind: task
title: Закрывать агентскую сессию при выходе из приложения
priority: 35
parent: STO-01MA0JRT2BNFPFXQS8CMR14YQX
created_at: 2026-12-16T23:31:02.3882995Z
updated_at: 2026-12-17T14:15:44.601567467Z
completed_at: 2026-12-17T14:15:44.601567467Z
deleted_at: null
---

PLAN 8.2 «закрыть сессию и корректно завершить процесс». app.go:149-157 (Run) закрывает только watcher и сохраняет state; AgentScreen.cancel/close не вызываются — дочерний процесс агента не завершается явно, полагается на разрыв пайпов при выходе. Закрывать агентскую сессию (и терминалы SecureHandler) при выходе из приложения; тест завершения процесса при quit через SimulationScreen. Полное доказательство в дочернем баге.
