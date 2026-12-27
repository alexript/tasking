---
schema: 1
id: TSK-01MAVE2VZ1PYAGACWF5X07397Q
kind: task
title: Автоперезагрузка, внешние изменения и защита правок
priority: 30
parent: STO-01MARJ6G9TBZZAPYH8RBYGHFZE
depends_on:
    - TSK-01MAVE2VHF7SJTMBT1YBKN3C7H
created_at: 2026-12-27T09:42:37.281917269Z
updated_at: 2026-12-27T22:11:41.182338494Z
completed_at: 2026-12-27T22:11:41.182338494Z
reopened_at: null
deleted_at: null
---

Автоматическая перезагрузка после сохранения в редакторе; подхват внешних изменений файлов — по явному действию пользователя (решение о watcher'е с debounce зафиксировать). Открытые экраны не теряют данных: несохранённые правки редактора переживают перезагрузку, устаревшее содержимое просмотрщика помечается и обновляется. Часть истории STO-01MARJ6G9TBZZAPYH8RBYGHFZE.
