---
schema: 1
id: TSK-01MA0K2WCVJNWP3CWZCPW4DKN7
kind: task
title: Раскрывать предков при переходах к сущности
priority: 15
parent: STO-01MA0JRT2BNFPFXQS8CMR14YQX
created_at: 2026-12-16T23:30:30.9393643Z
updated_at: 2026-12-16T23:30:30.9393643Z
completed_at: null
deleted_at: null
---

PLAN 6.3 «переход из результата к месту в дереве»; 6.2 переходы u/n/d/b. search.go:223-236 OpenRow вызывает app.selectNode(id), navigation.go:55-60 — SetCurrentNode(node), что в tview только устанавливает currentNode без раскрытия предков и прокрутки. Узлы строятся с SetExpanded(isExpanded(id)) (app.go:224), предки целевой сущности обычно свёрнуты — целевой узел невидим; rememberSelection добавит предков в сессию, но дерево уже построено, узел появляется только после следующего refresh. Раскрывать цепочку предков и прокручивать к узлу во всех переходах (поиск, родитель/потомок/зависимость); тест перехода из поиска при свёрнутых предках. Полное доказательство в дочернем баге.
