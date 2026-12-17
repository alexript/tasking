---
schema: 1
id: TSK-01MA0K3VAXP3BKC32WQ069W648
kind: task
title: Дебаунсить сохранение сессионного состояния
priority: 40
parent: STO-01MA0JRT2BNFPFXQS8CMR14YQX
created_at: 2026-12-16T23:31:02.6217101Z
updated_at: 2026-12-17T11:17:56.080594742Z
completed_at: 2026-12-17T11:17:56.080594742Z
deleted_at: null
---

app.go:109-113 SetChangedFunc → Select → rememberSelection → state.Save (session.go:41): атомарная запись файла состояния (tmp+rename) на каждый шаг курсора по дереву. Дебаунсить сохранение (например, 300-500 мс) и сохранять при выходе; тест количества записей при серии навигаций.
