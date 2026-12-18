---
schema: 1
id: TSK-01MA5B2R4KDWTEARMV9224STJW
kind: task
title: Экспонировать digest версии сущности MCP-клиентам
priority: 20
parent: STO-01MA5B2BRPAQ9X75RZGPFRD1G8
created_at: 2026-12-18T19:46:50.131281582Z
updated_at: 2026-12-18T23:52:55.415328821Z
completed_at: 2026-12-18T23:52:55.415328821Z
reopened_at: null
deleted_at: null
---

**Проблема**: `tasking_update` принимает `expected_version` (internal/mcpserver/write_tools.go:27), service корректно проверяет digest под локом (internal/service/service.go:471), но ни `EntityView` (internal/mcpserver/resources.go:16), ни ресурсы, ни результаты мутаций (`MutationOutput`, `tasking_get`, `tasking_tree`, `tasking_ready`) не возвращают digest файла, и нет инструмента для его получения. Агенты не могут получить версию, optimistic locking через MCP недоступен, все обновления идут last-write-wins: при работе нескольких агентов чужие правки перезаписываются без возможности отказаться от коммита на устаревшей версии.

**Что сделать**:
- Добавить поле версии (digest + exists, аналог `storage.Version`) в `EntityView` и в выходы мутаций; либо добавить инструмент `tasking_version`/расширить `tasking_get`.
- Проверить, что watcher-обновления и собственные записи синхронно поддерживают `s.project.Versions` (internal/service/external.go:34), чтобы версия в ответе соответствовала диску.
- Обновить typed-схемы инструментов, README.md и примеры в документации.
- Тест: агент читает версию, второй агент изменяет сущность, первый вызывает update со старым expected_version и получает структурированную ошибку `version_conflict`.

**Критерий готовности**: агент получает digest из MCP-ответа и использует его для CAS; конфликт версий возвращается как структурированная ошибка `version_conflict`.
