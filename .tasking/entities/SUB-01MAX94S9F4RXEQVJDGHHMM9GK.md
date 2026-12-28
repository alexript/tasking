---
schema: 1
id: SUB-01MAX94S9F4RXEQVJDGHHMM9GK
kind: subtask
title: Проверить общий reload через MCP, CLI и конкурентные вызовы
priority: 40
parent: TSK-01MAVE2W9AJVTH4552HJST679V
result: 'Добавлен tasking logic reload через общий Service.ReloadLogic: команда печатает files/definitions/errors и структурированные диагностики, при ошибках возвращает статус 1. Тесты покрывают dispatcher, внешнюю правку readinessRule в одном живом service до/после reload, чистый и broken отчёты; docs/business-logic.md и quick-start.md обновлены. Существующие MCP stdio reload/validate и TestReloaderConcurrentReloadsAndEvaluations проверены под race. go test ./..., go test -race ./..., go vet ./..., go build . прошли; реальный ./tasking logic reload --root . вывел 7 files/21 definitions/0 errors; покрытие 84,5%. Коммит 16d7c4a.'
created_at: 2026-12-28T02:54:46.063762164Z
updated_at: 2026-12-28T03:06:11.265753559Z
completed_at: 2026-12-28T03:06:11.265753559Z
reopened_at: null
deleted_at: null
---

Проверить и при необходимости укрепить интеграционные тесты: MCP logic reload и CLI используют общий application service, свежие слои доступны после перезагрузки, конкурентные reload/eval безопасны под race.

<!-- tasking-decompose:fingerprint=94b0064ddf3ecf6e2e04863bcad448c08be8b768b2d30b50646f05bc274ea014:index=0 -->
