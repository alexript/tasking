---
schema: 1
id: BUG-01MA0K8KHVG2FP4B4T1GNMXW2K
kind: bug
title: ApplyBindings частично мутирует реестр при конфликте клавиш
priority: 30
parent: TSK-01MA0K3GXPEM90Z7E972QDS9C7
created_at: 2026-12-16T23:33:38.4918585Z
updated_at: 2026-12-17T10:10:58.126537926Z
completed_at: 2026-12-17T10:10:58.126537926Z
deleted_at: null
---

bindings.go:20-47: строки 34-35 мутируют action.Keys до проверок 37-46; при ошибке строка 47 (обновление byKey) не достигается. Реестр: Hints() показывает новые клавиши, Handle() срабатывает по старым. Воспроизведение: два действия на одну клавишу в keys-конфиге.
