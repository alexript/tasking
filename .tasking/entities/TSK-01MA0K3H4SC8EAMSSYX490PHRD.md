---
schema: 1
id: TSK-01MA0K3H4SC8EAMSSYX490PHRD
kind: task
title: Подключить спиннер к долгим операциям TUI
priority: 35
parent: STO-01MA0JRT2BNFPFXQS8CMR14YQX
created_at: 2026-12-16T23:30:52.1854612Z
updated_at: 2026-12-17T10:35:03.817311603Z
completed_at: 2026-12-17T10:35:03.817311603Z
deleted_at: null
---

tvxwidgets.Spinner создаётся в app.go:30,85,104 и добавлен в футер, но Start()/обновления не вызываются — мёртвый элемент UI; долгие операции (старт агента, большие проекты) не индицируются. Подключить спиннер к долгим операциям (старт/поток ACP, загрузка) через QueueUpdateDraw; тест видимости спиннера во время операции.
