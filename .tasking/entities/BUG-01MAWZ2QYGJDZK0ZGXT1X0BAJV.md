---
schema: 1
id: BUG-01MAWZ2QYGJDZK0ZGXT1X0BAJV
kind: bug
title: Race Session при flushSession и навигации дерева
priority: 10
parent: TSK-01MAVE2TVVPBQJWSTJTSSA1QQ1
result: 'Все продуктовые записи Session синхронизированы через sessionMu: setBranchExpandedID, expandAncestors, rememberSelection, resizeTree, clearSelection и restartUXSession. Добавлен rememberSelectionLocked для вызовов под уже захваченным мьютексом без рекурсивной блокировки. TestSessionFlushConcurrentWithTreeUpdates выполняет 100 конкурентных flush/навигационных обновлений; вместе с TestRegressionRunHistoryViewerAndScreens прошёл 10 повторов под race. Коммит f84a26b (`fix(tui): synchronize session state updates`). Полные go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84.6%.'
created_at: 2026-12-27T23:58:53.392256605Z
updated_at: 2026-12-28T00:08:27.809255764Z
completed_at: 2026-12-28T00:08:27.809255764Z
reopened_at: null
deleted_at: null
---

Полный race-прогон обнаружил, что App.expandAncestors и rememberSelection изменяют Session.Expanded/Collapsed/Selected без sessionMu, а flushSession под sessionMu одновременно копирует Session. Воспроизводится в TestRegressionRunHistoryViewerAndScreens и смежных тестах навигации: session.go:80/81/87 против flushSession session.go:110. Нужно единообразно синхронизировать изменения Session и снимок для сохранения, не блокируя UI.
