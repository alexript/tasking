---
schema: 1
id: TSK-01MA0JZNTMJ0DERNCY3HG15J6W
kind: task
title: Добавить TUI-сценарий переподключения после ошибки агента
priority: 20
parent: STO-01MA0JXYX8H8JYAJ7WDHGSBN4H
created_at: 2026-12-16T23:28:45.9089284Z
updated_at: 2026-12-17T08:02:32.230911869Z
completed_at: 2026-12-17T08:02:32.230911869Z
deleted_at: null
---

PLAN 8.2: «повторно подключиться после ошибки агента» — единственный нереализованный сценарий списка 8.2 в TUI. internal/tui/agent.go:179-202 при ошибке старта или закрытии канала updates goroutine просто завершается (append "Error: ..."), экран остаётся «Agent is not ready» (agent.go:212-214); механика reconnect или индикация «сессия умера» отсутствует, хотя в acpclient Manager.Reconnect реализован и покрыт тестом (session_test.go:51-65 после os.Exit(2)). Добавить действие переподключения на агентском экране (повторный initialize + new session, сохранение контекста), индикацию смерти процесса и тест через SimulationScreen/тестового агента.
