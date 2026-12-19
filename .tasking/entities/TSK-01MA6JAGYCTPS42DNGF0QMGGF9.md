---
schema: 1
id: TSK-01MA6JAGYCTPS42DNGF0QMGGF9
kind: task
title: Диагностика отказов завершения для агентов
priority: 40
parent: STO-01MA5B2BRPAQ9X75RZGPFRD1G8
result: 'Выполнено в коммите d5a2dac: диагностика not_manually_completable улучшена (незавершённые дети с ID и kind или правило автозавершения), l10n в 9 локалях, регрессионный тест в internal/domain/status_test.go, дочерний баг BUG-01MA6JANX1ZVDYV5XJAWPRZ67W закрыт. Полные test/race/vet/build проходят.'
created_at: 2026-12-19T07:12:39.372445696Z
updated_at: 2026-12-19T07:27:14.890098422Z
completed_at: 2026-12-19T07:27:09.773630757Z
reopened_at: null
deleted_at: null
---

Улучшить диагностические сообщения доменных отказов, наблюдаемых через MCP: сейчас они повторяют ID сущности и не объясняют причину. Область: ErrNotManuallyCompletable (сообщение не называет незавершённых детей) и, по возможности, аналогичные однотипные обёртки domain.WithEntityID. Регрессионные тесты на формулировки; обновить документацию кодов ошибок, если потребуется.
