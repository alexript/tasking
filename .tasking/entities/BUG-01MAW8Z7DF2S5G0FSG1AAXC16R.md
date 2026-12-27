---
schema: 1
id: BUG-01MAW8Z7DF2S5G0FSG1AAXC16R
kind: bug
title: tasking_pick_work выдаёт задачу с незавершённой зависимостью как ready
priority: 10
parent: TSK-01MA4WWJRM018VSDS6GJQ785GN
created_at: 2026-12-27T17:32:29.487109793Z
updated_at: 2026-12-27T17:39:51.765549171Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Наблюдаемое поведение
2026-12-27 tasking_pick_work (default selection_mode) вернул задачу TSK-01MAVE2RPHPFJ8AQRBTFQGSBG5 («Неблокируемость TUI при исполнении логики») как selected с state="ready", хотя у неё незавершённая зависимость TSK-01MAVE2RCN964H0221F8SBMVT5. tasking_complete этой задачи домен отклонил: entity_blocked «у сущности есть незавершённые зависимости: [TSK-01MAVE2RCN964H0221F8SBMVT5]». Подбор выдал задачу, которую невозможно завершить.

## Результаты расследования (2026-12-27, коммит d4a3790)
Аномалия на текущем коде НЕ воспроизводится end-to-end: регрессионный тест TestPickWorkExcludesDependencyBlockedTask (internal/mcpserver/pick_work_blocked_test.go) через реальный stdio MCP-сеанс подтверждает, что задача с незавершённой видимой зависимостью не становится selected — она попадает в blocked_candidates с перечнем блокирующих зависимостей. Юнит-проверка internal/query (PickWork по синтетической карте сущностей) и все слои пути (mcpserver pickWorkTool → Service.PickWork → query.PickWork → domain.BlockedDependencies) фильтруют blocked корректно.

## Текущая гипотеза
Сбой наблюдался в долгоживущем MCP-сервере сессии; возможны: (1) рассинхрон между reload сущностей и индексом/кешем на момент вызова, (2) состояние зависимости на момент pick отличалось от предполагаемого (например, переоткрытие/изменение зависимости между pick и complete вне этой сессии), (3) race при конкурентном обновлении хранилища. Конкретный повтор не получен.

## Что сделано
Регрессионный тест закреплён в сьюте (d4a3790). Баг остаётся открытым: при повторении нужен конкретный сценарий (снимок сущностей на момент pick, идентификатор сессии сервера, время между pick и complete). Возможное направление аудита: кеш сущностей в Service.Reload при конкурентных писателях и отсутствие пересчёта blocked после внешних изменений в уже загруженной карте.
