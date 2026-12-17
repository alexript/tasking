---
schema: 1
id: BUG-01MA0K8AF9AW87N8ZATJGK2V3B
kind: bug
title: Переходы к сущности не раскрывают предков
priority: 15
parent: TSK-01MA0K2WCVJNWP3CWZCPW4DKN7
created_at: 2026-12-16T23:33:29.1932445Z
updated_at: 2026-12-17T07:53:03.625945766Z
completed_at: 2026-12-17T07:53:03.625945766Z
deleted_at: null
---

search.go:223-236 OpenRow → app.selectNode; navigation.go:55-60 SetCurrentNode без раскрытия предков (tview treeview.go:385-388 только currentNode = node). Узлы строятся SetExpanded(isExpanded(id)) (app.go:224); предки свёрнуты → целевой узел невидим; узел появляется только после следующего refresh. Затрагивает все переходы u/n/d/b и переход из поиска.
