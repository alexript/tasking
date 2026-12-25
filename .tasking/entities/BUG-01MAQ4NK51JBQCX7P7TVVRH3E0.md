---
schema: 1
id: BUG-01MAQ4NK51JBQCX7P7TVVRH3E0
kind: bug
title: tasking_search через MCP возвращает неполный список историй
priority: 80
parent: TSK-01MAP2A39PQQEM65FMX63YVWPZ
created_at: 2026-12-25T17:41:07.361566564Z
updated_at: 2026-12-25T17:41:07.361566564Z
completed_at: null
reopened_at: null
deleted_at: null
---

tasking_search через MCP возвращает неполные результаты: запрос с kinds=["story"] и pattern "*" (limit 200) вернул всего 1 историю (STO-01MAPSTXQB523FQ8PNHXSFWP0A), хотя на диске в .tasking/entities находится 83 файла историй (STO-*).

Что проверено:
- tasking_search(kinds=["story"], pattern="*", limit=200) → counts.kinds.story=1, total=1.
- Поиск дочерних сущностей эпика EPI-01MAPSEN2VFCSPNHXGYFFZCSZR через parent_id → 1 результат вместо 6.
- Прямая проверка исходных Markdown-файлов .tasking/entities (поле parent: во front matter) показывает 6 историй у эпика и 83 истории всего.

При этом в TUI те же истории в эпике видны полностью — проблема проявляется именно на стороне MCP (некорректная выдача tasking_search / возможно рассинхрон поискового индекса или неверная фильтрация по kinds в MCP-слое).

Блокирующее влияние: агенты через MCP получают неполную картину проекта — невозможно надёжно находить истории и задачи, просить выборку «истории без задач» и т.п.; выборка через файлы обходится вручную.
