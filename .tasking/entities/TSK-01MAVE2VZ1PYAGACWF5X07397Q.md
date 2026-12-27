---
schema: 1
id: TSK-01MAVE2VZ1PYAGACWF5X07397Q
kind: task
title: Автоперезагрузка, внешние изменения и защита правок
priority: 30
parent: STO-01MARJ6G9TBZZAPYH8RBYGHFZE
depends_on:
    - TSK-01MAVE2VHF7SJTMBT1YBKN3C7H
result: 'После успешного Save редактор автоматически перезагружает слои; внешние изменения подхватываются явным r без watcher/debounce. Refresh обновляет clean buffers, сохраняет dirty edits и помечает внешне изменённый viewer локализованным `[external update]` во всех 9 локалях. Неизменённое после собственного Save содержимое сохраняет undo/redo историю. Reload сериализован; pre-Run путь синхронен, во время App.Run обновления идут через tview event loop; тестовый cleanup ожидает фоновые reload. Добавлены тесты автоreload, внешнего текста и сохранения dirty edits; docs обновлена. Коммит a7ddf84 (`feat(tui): reload logic after editor saves`). Полные go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84.6%.'
created_at: 2026-12-27T09:42:37.281917269Z
updated_at: 2026-12-27T22:44:48.160598012Z
completed_at: 2026-12-27T22:11:41.182338494Z
reopened_at: null
deleted_at: null
---

Автоматическая перезагрузка после сохранения в редакторе; подхват внешних изменений файлов — по явному действию пользователя (решение о watcher'е с debounce зафиксировать). Открытые экраны не теряют данных: несохранённые правки редактора переживают перезагрузку, устаревшее содержимое просмотрщика помечается и обновляется. Часть истории STO-01MARJ6G9TBZZAPYH8RBYGHFZE.
