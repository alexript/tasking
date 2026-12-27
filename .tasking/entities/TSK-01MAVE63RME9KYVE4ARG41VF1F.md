---
schema: 1
id: TSK-01MAVE63RME9KYVE4ARG41VF1F
kind: task
title: 'CLI: tasking logic validate с ненулевым кодом выхода'
priority: 30
parent: STO-01MARJ794DH6S2H1ZVM5QBPK2E
depends_on:
    - TSK-01MAVE63EZKTBW7VZPSVFMMQX5
result: 'Добавлен `tasking logic validate`: общий Service.ValidateLogic перезагружает слои и вызывает каждую активную hook-точку на фиксированном snapshot, проверяя вычисление/арность, тип результата и permitted values через logic.ValidateHookResult. Диагностика содержит severity/category/layer/file/position/message и не меняет runtime journal. CLI печатает `logic valid` при успехе, а ошибки отдаёт в stderr с ненулевым статусом. Добавлены сервисные и реальные CLI-тесты parse error, unexpected result, wrong arity; обновлены quick-start и business-logic docs. Коммит 202805e (`feat(cli): validate layered logic and hooks`). Полные go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84.5%.'
created_at: 2026-12-27T09:44:23.572028232Z
updated_at: 2026-12-27T22:59:15.274178127Z
completed_at: 2026-12-27T22:59:15.274178127Z
reopened_at: null
deleted_at: null
---

`tasking logic validate`: парсинг всех слоёв выбранным интерпретатором и проверка контрактов hook-точек; ошибки с файлом, позицией и причиной в stderr, ненулевой код выхода. Диагностика согласована с TUI и MCP (общий application service). Часть истории STO-01MARJ794DH6S2H1ZVM5QBPK2E.
