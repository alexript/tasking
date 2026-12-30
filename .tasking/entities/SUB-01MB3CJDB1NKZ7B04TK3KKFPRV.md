---
schema: 1
id: SUB-01MB3CJDB1NKZ7B04TK3KKFPRV
kind: subtask
title: Матрица использования текстовых цветов и замер контраста
priority: 20
parent: TSK-01MAXWHYK20ANBQYV72D6H8TVZ
created_at: 2026-12-30T11:50:04.897945883Z
updated_at: 2026-12-30T11:50:04.897945883Z
completed_at: null
reopened_at: null
deleted_at: null
---

Построить фактическую матрицу пар «текст-на-фоне» в реальных виджетах TUI по описанию родительской задачи (дерево State/Kind и Muted, подписи/подсказки форм, статусная строка, lisp-подсветка, экраны regressions/UX, selected-состояния, фактические места рисования InverseText / TertiaryTextColor и пользовательских тем). Пары, уже покрытые TestBuiltinControlContrast, не дублировать, но перечислить как контекст. Замерить WCAG 2.1 контраст для всех 7 встроенных тем (порог 4.5:1) воспроизводимым способом (go test/script по tcell цветам), зафиксировать полную таблицу результатов в result подзадачи. Код поведения не менять.

<!-- tasking-decompose:fingerprint=e7a9b6b2ddbf0df7645f00e6e70b90d638fb80284e52358d05468ea02c2588ca:index=0 -->
