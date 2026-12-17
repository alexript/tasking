---
schema: 1
id: TSK-01MA0K489MWP5FQSSZE1SM0PN6
kind: task
title: Подсвечивать совпадения в ID и описании на экране поиска
priority: 40
parent: STO-01MA0JRT2BNFPFXQS8CMR14YQX
created_at: 2026-12-16T23:31:15.8921034Z
updated_at: 2026-12-17T11:22:50.228387507Z
completed_at: 2026-12-17T11:22:50.228387507Z
deleted_at: null
---

PLAN 5.2/6.3: подсветка позиций совпадений. search.go:293 использует только result.Highlights[query.MatchTitle]; совпадения по ID и описанию не подсвечиваются. Отображать подсветку и для ID (в таблице), и для описания (в предпросмотре); тест подсветки по каждому полю.
