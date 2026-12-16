---
schema: 1
id: TSK-01MA0K3GXPEM90Z7E972QDS9C7
kind: task
title: Сделать ApplyBindings атомарным при конфликтах
priority: 30
parent: STO-01MA0JRT2BNFPFXQS8CMR14YQX
created_at: 2026-12-16T23:30:51.9582458Z
updated_at: 2026-12-16T23:30:51.9582458Z
completed_at: null
deleted_at: null
---

ActionRegistry.ApplyBindings (bindings.go:20-47) заменяет action.Keys в цикле (34-35) до полной проверки конфликтов вторым циклом (37-46); при ошибке byKey не обновляется (строка 47 не достигается) — реестр остаётся несогласованным: Hints() показывает новые клавиши, Handle() срабатывает по старым. Сделать двухфазную валидацию (все проверки до любой мутации) или откат; тест на конфликтующий набор клавиш. Полное доказательство в дочернем баге.
