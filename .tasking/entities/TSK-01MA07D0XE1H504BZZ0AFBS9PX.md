---
schema: 1
id: TSK-01MA07D0XE1H504BZZ0AFBS9PX
kind: task
title: Исправить создание сущностей bug через tasking_create
priority: 0
parent: STO-01MA07CAKAND24QNN3APXQCJ29
created_at: 2026-12-16T20:06:20.334260941Z
updated_at: 2026-12-16T21:01:12.5685826Z
completed_at: 2026-12-16T21:01:12.5685826Z
deleted_at: null
---

При реальном вызове tasking_create с kind=bug сервер дважды вернул MCP error -32602: 'Structured content does not match the tool's output schema: data must have required property entity, data must NOT have additional properties'. Аналогичные вызовы для epic, story, task и subtask успешны. Markdown-файлы для bug при ошибке не создаются, tasking_validate остаётся valid.

Проверить входную и выходную JSON Schema tasking_create для всех пяти типов и устранить рассогласование typed output. Добавить end-to-end тест реальным MCP-клиентом через stdio, который создаёт epic/story/task/subtask/bug и повторно читает каждую сущность. Отдельно проверить, что при ошибке не остаётся частично созданного файла или зарегистрированного resource.
