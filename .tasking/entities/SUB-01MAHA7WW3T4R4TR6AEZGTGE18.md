---
schema: 1
id: SUB-01MAHA7WW3T4R4TR6AEZGTGE18
kind: subtask
title: 'Форма плана: создание и редактирование'
priority: 500
parent: TSK-01MA4VC5EJEM89M1HAYR5C29CB
created_at: 2026-12-23T11:23:03.427202906Z
updated_at: 2026-12-23T11:23:03.427202906Z
completed_at: null
reopened_at: null
deleted_at: null
---

Открыть форму создания плана из браузера регрессионных планов (Insert) и форму редактирования из просмотра плана (клавиша e): поля title и description. Сохранение через CreateRegressionPlan/UpdateRegressionPlan с ExpectedVersion, снятой при открытии формы; конфликт версии показывает ошибку и не затирает ввод. Пустой title подсвечивается field-level ошибкой. Esc/Cancel при несохранённых изменениях требует подтверждения. Ctrl+P показывает Markdown preview текущего ввода. После сохранения список планов в браузере обновляется. Локали en-US и ru-RU через localetl, тесты TUI через SimulationScreen.

<!-- tasking-decompose:fingerprint=48870e834299553075ac5e1788f13eab0337d46319f276ecc71bc81318827f61:index=0 -->
