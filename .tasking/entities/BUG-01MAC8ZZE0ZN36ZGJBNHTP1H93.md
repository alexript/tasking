---
schema: 1
id: BUG-01MAC8ZZE0ZN36ZGJBNHTP1H93
kind: bug
title: MCP-создание игнорирует default_priority конфигурации
priority: 9223372036854775807
parent: TSK-01MAC8ZTTG46TEWE0BD5W3SWMH
result: |-
    Исправлено (коммит c727eea): единый источник дефолтного приоритета.

    ## Что сделано
    - internal/service/service.go: service.Create при input.Priority == nil применяет s.config.Int("default_priority." + string(kind)) вместо оставления domain.DefaultPriority (MaxInt64). Явный приоритет используется как есть; некорректное конфигурационное значение (не число) отклоняет создание с ошибкой Config.Int, MaxInt64 остаётся только внутри домена как «не задано».
    - Поведение TUI и MCP совпадает: TUI-форма передаёт явное значение из default_priority.<kind>, MCP/CLI передают nil — сервис разрешает тот же конфиг.

    ## Тесты
    - service/service_test.go TestCreateAppliesConfiguredDefaultPriority: конфиг default_priority.task=33 → 33; дефолт epic → встроенные 20; явный приоритет не тронут (покрыто существующими тестами).
    - TestCreateRejectsInvalidConfiguredDefaultPriority: default_priority.task="banana" → ошибка, сущность не создана.
    - mcpserver/write_tools_test.go TestCreateToolAppliesConfiguredDefaultPriority: tasking_create без priority через реальный stdio client → 20 (встроенный дефолт), с явным priority 7 → 7.
    - internal/tui/tree_test.go: два layout-теста неявно полагались на ширину колонки MaxInt64 (при дефолте 20 полный layout помещался на 40 колонках и не сжимался) — приоритеты фикстуры явно зафиксированы domain.DefaultPriority через service.Update + Refresh, тесты снова детерминированы.

    ## Проверки
    - gofmt, go test ./... (флейки TestUXDriverStartWithCanceledContextReleasesSession/TestUXClickPriorityFocusesInput подтверждены нагрузочными — последовательно зелёные), go test -race (service/cli/storage/mcpserver), go vet, go build, coverage 84.0% (check-coverage OK).

    ## Документация
    README правки не требовал (описание default_priority уже соответствуют единому источнику дефолта).
created_at: 2026-12-21T12:25:03.16815229Z
updated_at: 2026-12-22T11:41:52.719542054Z
completed_at: 2026-12-22T11:41:52.719542054Z
reopened_at: null
deleted_at: null
---

## Наблюдаемое поведение
`service.Create` при `Priority == nil` оставляет `domain.DefaultPriority` (math.MaxInt64), поэтому `tasking_create` через MCP без явного priority создаёт сущность с приоритетом 9223372036854775807. TUI-форма при создании применяет `default_priority.<kind>` из конфигурации (по умолчанию 20) через `EntityForm.setDefaultPriority`. В итоге одна и та же операция через разные интерфейсы даёт разные приоритеты: эпик, созданный MCP, отобразился в дереве как `p9223372036854775807`, хотя конфиг задаёт `default_priority.epic: 20`.

## Ожидаемое поведение
Единый источник дефолта: при `Priority == nil` сервис должен применять значение `default_priority.<kind>` из конфигурации проекта (та же логика, что и TUI-форма), а MaxInt64 остаётся только внутри домена как «не задано». Поведение TUI и MCP совпадает.

## Проверка
Тест: создание без priority через service при конфиге с default_priority возвращает значение из конфига; тест, что TUI и MCP дают одинаковый результат; проверка отображения в дереве.
