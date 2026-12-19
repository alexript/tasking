---
schema: 1
id: TSK-01MA6JAGYCTPS42DNGF0QMGGF9
kind: task
title: Диагностика отказов завершения для агентов
priority: 40
parent: STO-01MA5B2BRPAQ9X75RZGPFRD1G8
created_at: 2026-12-19T07:12:39.372445696Z
updated_at: 2026-12-19T07:12:39.372445696Z
completed_at: null
reopened_at: null
deleted_at: null
---

Улучшить диагностические сообщения доменных отказов, наблюдаемых через MCP: сейчас они повторяют ID сущности и не объясняют причину. Область: ErrNotManuallyCompletable (сообщение не называет незавершённых детей) и, по возможности, аналогичные однотипные обёртки domain.WithEntityID. Регрессионные тесты на формулировки; обновить документацию кодов ошибок, если потребуется.
