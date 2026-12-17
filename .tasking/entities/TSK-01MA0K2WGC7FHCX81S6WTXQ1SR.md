---
schema: 1
id: TSK-01MA0K2WGC7FHCX81S6WTXQ1SR
kind: task
title: Применять поисковые настройки из конфигурации в TUI и MCP
priority: 20
parent: STO-01MA0JRT2BNFPFXQS8CMR14YQX
created_at: 2026-12-16T23:30:31.0522042Z
updated_at: 2026-12-17T08:25:53.052704082Z
completed_at: 2026-12-17T08:25:53.052704082Z
deleted_at: null
---

PLAN 6.4 «параметры поиска» и 4 «проектный слой может переопределять поисковые предпочтения». Настройки search.sort/search.group/search.limit (config.go:40-44) сохраняются во всех слоях и редактируются на экране настроек (settings.go:77-78,171), но не применяются: экран поиска всегда стартует relevance/none (search.go:147-163 читает только свои dropdown с индекса 0), SearchInput (service/search.go:5-10) не имеет Limit, search.limit не потребляется нигде (grep — только settings.go и тесты). Значения в настройках редактируются свободным текстом без валидации (можно сохранить «banana»), sort передаётся одной строкой при списочной модели. Читать настройки при старте экрана поиска, добавить лимит в SearchInput и MCP tasking_search, валидировать значения в настройках; тесты.
