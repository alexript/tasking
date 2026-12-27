---
schema: 1
id: SUB-01MAVN992DBS3FR7N2MWB03RN4
kind: subtask
title: TUI-экран редактора личного слоя логики
priority: 20
parent: TSK-01MAVE0VDNVZ6F961Q8NNYK5S2
depends_on:
    - SUB-01MAVN8QMDYKJ5G8ANJPPSRN7G
created_at: 2026-12-27T11:48:27.34144475Z
updated_at: 2026-12-27T11:48:34.99319315Z
completed_at: null
reopened_at: null
deleted_at: null
---

TUI-экран редактора личного слоя на базе просмотрщика: из экрана списка исходников и просмотра файл личного слоя открывается в редакторе (textarea, правка, сохранение по Ctrl+S через сервисный write-API SUB-01MAVN8QMDYKJ5G8ANJPPSRN7G), файлы base/project открываются read-only с действием «скопировать в личный слой» как стартовой точкой. Редактирование только личного слоя. Строки через localetl, регистрация в справке, тесты tcell.SimulationScreen (открытие, правка, сохранение, копирование, отказ записи base). Часть задачи TSK-01MAVE0VDNVZ6F961Q8NNYK5S2.
