---
schema: 1
id: BUG-01MAWZ2QYGJDZK0ZGXT1X0BAJV
kind: bug
title: Race Session при flushSession и навигации дерева
priority: 10
parent: TSK-01MAVE2TVVPBQJWSTJTSSA1QQ1
created_at: 2026-12-27T23:58:53.392256605Z
updated_at: 2026-12-27T23:58:53.392256605Z
completed_at: null
reopened_at: null
deleted_at: null
---

Полный race-прогон обнаружил, что App.expandAncestors и rememberSelection изменяют Session.Expanded/Collapsed/Selected без sessionMu, а flushSession под sessionMu одновременно копирует Session. Воспроизводится в TestRegressionRunHistoryViewerAndScreens и смежных тестах навигации: session.go:80/81/87 против flushSession session.go:110. Нужно единообразно синхронизировать изменения Session и снимок для сохранения, не блокируя UI.
