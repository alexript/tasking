---
schema: 1
id: BUG-01MAGV5R12808R6PY0JSM29NWP
kind: bug
title: Агрегированные вопросы требуют выгрузки всех сущностей через tasking_search
priority: 30
parent: TSK-01MAGV5GR7WYW0V4PZQQHBPV4Q
result: 'tasking_search теперь возвращает counts: total до limit-обрезки плюс счётчики states и kinds по тому же набору совпадений. MCP-инструмент всегда включает counts (IncludeCounts в service.Search), TUI-поиск не изменился (флаг выключен). Реализация: query.Counts/CountResults в internal/query/counts.go; прокидывание через service.SearchResult и mcpserver SearchOutput; тесты в query, service и mcpserver (включая случай limit 1 при 4 совпадениях, total=4). README дополнен описанием counts. Проверки: gofmt, go test ./..., -race, vet, build, coverage 83.5%. Коммит 8eac366.'
created_at: 2026-12-23T06:59:44.29050673Z
updated_at: 2026-12-23T07:16:53.535528625Z
completed_at: 2026-12-23T07:16:53.535528625Z
reopened_at: null
deleted_at: null
---

Что было запрошено: количество открытых сущностей в проекте через MCP-интерфейс Tasking.

Что было предпринято:
1. tasking_search с пустым pattern и limit 100 — вернул полный payload сущностей (описания на сотни символов каждый), вывод клиента обрезался на ~100 КБ без агрегированных счётчиков; поле total в ответе отсутствует, пагинация вслепую.
2. tasking_ready — только готовая к работе работа, не все открытые сущности.
3. tasking_tree / tasking_pick_work — дерево и единичный выбор, сводок нет.

Точное поведение: ни один MCP-инструмент не возвращает количества сущностей по состояниям или видам; для подсчёта нужно выгрузить все сущности целиком.

Влияние: точный ответ потребовал обхода MCP-интерфейса — прямой grep по .tasking/entities (completed_at: null и deleted_at: null), 96 открытых из 436. Для агентов, которым доступ к файлам запрещён, ответ недостижим.

Ожидаемое поведение: tasking_search возвращает total (число совпадений до limit) и, как минимум, счётчики по состояниям; либо существует лёгкий инструмент статистики.
