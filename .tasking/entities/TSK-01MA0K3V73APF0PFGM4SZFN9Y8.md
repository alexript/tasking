---
schema: 1
id: TSK-01MA0K3V73APF0PFGM4SZFN9Y8
kind: task
title: Реализовать изменение и сохранение пропорций панелей
priority: 40
parent: STO-01MA0JRT2BNFPFXQS8CMR14YQX
created_at: 2026-12-16T23:31:02.4990257Z
updated_at: 2026-12-17T11:10:50.834382038Z
completed_at: 2026-12-17T11:10:50.834382038Z
deleted_at: null
---

PLAN 4 «размеры панелей» в сессионном состоянии. TreeProportion/DetailProportion читаются при старте (app.go:100-101), но механизма изменения пропорций нет: SetProportion/resize-обработчики отсутствуют, значения не меняются после первого запуска (запись — только в internal/state/session.go и тестах). Реализовать изменение пропорций клавиатурой и/или мышью с записью в сессию; тест сохранения пропорций.
