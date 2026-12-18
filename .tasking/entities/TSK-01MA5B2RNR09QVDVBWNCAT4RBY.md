---
schema: 1
id: TSK-01MA5B2RNR09QVDVBWNCAT4RBY
kind: task
title: Сквозные конкурентные тесты и документация модели конкурентности
priority: 50
parent: STO-01MA5B2BRPAQ9X75RZGPFRD1G8
created_at: 2026-12-18T19:46:50.680760249Z
updated_at: 2026-12-18T19:46:50.680760249Z
completed_at: null
deleted_at: null
---

**Проблема**: конкурентность покрыта только TestMCPAndTUIConcurrentIntegration (internal/mcpserver/integration_test.go:20, два клиента, по 5 обновлений разных сущностей) и unit-тестами flock (internal/storage/atomic_test.go). Нет сквозных тестов нескольких реальных MCP-процессов на смешанных операциях и нет документированной модели конкурентности для агентов, которые выбирают между expected_version и last-write-wins.

**Что сделать**:
- Сквозной тест: два и более реальных stdio MCP-процесса над одним проектом выполняют смешанные операции create/update/complete/delete/get/tree/search; проверить отсутствие потери обновлений, согласованность дерева после завершения и отсутствие скрытых гонок.
- Стресс-подмножество под race-детектором и в CI.
- Задокументировать модель конкурентности в PLAN.md и README.md: единица сериализации (project lock), атомарность записей, роль expected_version, поведение при version_conflict, ограничения свежести чтений.

**Критерий готовности**: конкурентные сценарии покрыты тестами с реальными MCP-процессами; модель конкурентности описана в PLAN.md и README.md; стандартные test/race/vet/build/coverage проходят.
