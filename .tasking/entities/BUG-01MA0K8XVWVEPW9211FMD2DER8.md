---
schema: 1
id: BUG-01MA0K8XVWVEPW9211FMD2DER8
kind: bug
title: Предпросмотр не очищается на строках заголовков групп
priority: 40
parent: TSK-01MA0K485YWXRTXNM7010GNWYZ
created_at: 2026-12-16T23:33:49.0529033Z
updated_at: 2026-12-17T11:36:59.998895058Z
completed_at: 2026-12-17T11:36:59.998895058Z
deleted_at: null
---

search.go:202-214: при группировке Select(1,0) может выделить строку заголовка группы; preview() при отсутствии rowResults[row] просто выходит — в панели остаётся предпросмотр предыдущей сущности, вводящий в заблуждение.
