---
schema: 1
id: EPI-01MA5B1VE47J920WP1JPGH60BN
kind: epic
title: Устойчивость к одновременной работе нескольких агентов через MCP
priority: 10
created_at: 2026-12-18T19:46:20.740033653Z
updated_at: 2026-12-19T07:43:05.610106936Z
completed_at: 2026-12-19T07:43:05.610106936Z
reopened_at: null
deleted_at: null
---

Обеспечить предсказуемую и корректную работу Tasking, когда с одним проектом одновременно через MCP работают несколько агентов (плюс TUI и CLI), активно создавая и изменяя сущности, документы и конфигурацию.

## Контекст

Аудит от 2026-12-18 подтвердил корректность базовой механики: кросс-процессный flock `.tasking/.lock` (internal/storage/lock.go), сериализация мутаций через service (internal/service/service.go), оптимистическая проверка expected_version под локом, атомарные записи temp+rename+fsync (internal/storage/atomic.go), строгий порядок захвата локов (service mutex → project flock → git flock), что исключает дедлоки. Есть конкурентный интеграционный тест TestMCPAndTUIConcurrentIntegration (internal/mcpserver/integration_test.go).

## Найденные проблемы

1. Read-инструменты MCP отдают данные из in-memory индекса, который обновляется только fsnotify-watcher с debounce 100ms: чтение сразу после чужой записи может вернуть stale-данные или entity not found; fsnotify не гарантирует доставку событий.
2. `tasking_update` принимает `expected_version`, но EntityView, ресурсы и результаты мутаций не возвращают digest файла — агенты не могут получить версию и фактически CAS недоступен, все обновления идут last-write-wins.
3. `ApplyExternal` сравнивает события только по `UpdatedAt`: при совпадении секунд возможно применение более старой версии поверх более новой (out-of-order).
4. `storage.LockProject` ждёт flock до отмены контекста: MCP-запрос без таймаута может блокироваться неограниченно долго при зависании другого держателя.
5. Отсутствуют сквозные конкурентные тесты нескольких реальных MCP-процессов и документированная модель конкурентности.

## Критерий готовности эпика

Два и более одновременных MCP-процесса выполняют смешанные операции create/update/complete/delete/get/tree/search: ни одной потери обновления, ни одного зависания без диагностики, агент может использовать expected_version для CAS, read-after-write от другого процесса возвращает актуальные данные, стандартные test/race/vet/build/coverage проходят, модель конкурентности описана в PLAN.md и README.md.
