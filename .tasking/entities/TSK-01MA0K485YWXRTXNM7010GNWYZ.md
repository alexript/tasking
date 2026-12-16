---
schema: 1
id: TSK-01MA0K485YWXRTXNM7010GNWYZ
kind: task
title: Очищать предпросмотр на строках заголовков групп
priority: 40
parent: STO-01MA0JRT2BNFPFXQS8CMR14YQX
created_at: 2026-12-16T23:31:15.7740969Z
updated_at: 2026-12-16T23:31:15.7740969Z
completed_at: null
deleted_at: null
---

search.go:202-214: Select(1,0) может выделить строку заголовка группы; preview() при отсутствии rowResults[row] просто выходит, оставляя текст предыдущего предпросмотра. Очищать предпросмотр на групповых строках (пусто/«Group: …»); тест выделения заголовка группы. Полное доказательство в дочернем баге.
