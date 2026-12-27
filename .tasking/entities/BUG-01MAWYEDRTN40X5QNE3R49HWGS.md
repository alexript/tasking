---
schema: 1
id: BUG-01MAWYEDRTN40X5QNE3R49HWGS
kind: bug
title: UX create-first-task зависает после создания сущности
priority: 10
parent: TSK-01MAVE65KH3F40Q1J2FK1YFN34
result: 'Причина зависания устранена: StartUXDriver теперь читает initialDraw до запуска App.Run, поэтому первый кадр всегда учитывается и awaitFirstDraw не ждёт несуществующий следующий. Добавлен TestUXDriverRepeatedStartClose (50 итераций). Проверки: 10 повторов driver start/close, 5 полных internal/ux и полный go test ./... успешны. Коммит a9d720b (`fix(ux): capture initial draw before app starts`).'
created_at: 2026-12-27T23:47:47.610528666Z
updated_at: 2026-12-27T23:59:04.222029611Z
completed_at: 2026-12-27T23:59:04.222029611Z
reopened_at: null
deleted_at: null
---

При стандартном `go test ./...` пакет internal/ux превысил 10m: TestProjectScenariosRunAtSupportedSizes/create-first-task#01 не завершился. Стек показывает запущенный tview.Application.Run в UXDriver.runApp, ожидание события в baseScreen.PollEvent; остальные пакеты прошли. Нужно установить причину отсутствия Stop после создания сущности и сделать сценарий детерминированно завершающимся.
