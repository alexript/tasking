---
schema: 1
id: BUG-01MAC8ZZE0ZN36ZGJBNHTP1H93
kind: bug
title: MCP-создание игнорирует default_priority конфигурации
priority: 9223372036854775807
parent: TSK-01MAC8ZTTG46TEWE0BD5W3SWMH
created_at: 2026-12-21T12:25:03.16815229Z
updated_at: 2026-12-21T12:25:03.16815229Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Наблюдаемое поведение
`service.Create` при `Priority == nil` оставляет `domain.DefaultPriority` (math.MaxInt64), поэтому `tasking_create` через MCP без явного priority создаёт сущность с приоритетом 9223372036854775807. TUI-форма при создании применяет `default_priority.<kind>` из конфигурации (по умолчанию 20) через `EntityForm.setDefaultPriority`. В итоге одна и та же операция через разные интерфейсы даёт разные приоритеты: эпик, созданный MCP, отобразился в дереве как `p9223372036854775807`, хотя конфиг задаёт `default_priority.epic: 20`.

## Ожидаемое поведение
Единый источник дефолта: при `Priority == nil` сервис должен применять значение `default_priority.<kind>` из конфигурации проекта (та же логика, что и TUI-форма), а MaxInt64 остаётся только внутри домена как «не задано». Поведение TUI и MCP совпадает.

## Проверка
Тест: создание без priority через service при конфиге с default_priority возвращает значение из конфига; тест, что TUI и MCP дают одинаковый результат; проверка отображения в дереве.
