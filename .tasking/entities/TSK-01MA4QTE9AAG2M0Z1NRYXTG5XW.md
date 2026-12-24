---
schema: 1
id: TSK-01MA4QTE9AAG2M0Z1NRYXTG5XW
kind: task
title: Персона обычного программиста
priority: 600
parent: STO-01MA4QRQ9B518MNB80GQ8XPBQV
result: 'Добавлена `.tasking/ux/personas/software-engineer.yaml` (version 1): повседневные create/search/edit/complete, dependency navigation, work selection, documents, diagnostics и ACP без знания реализации; эффективность клавиатуры/мыши, ясность ошибок, сохранение контекста, лишние действия, использование только подсказок текущего snapshot. Smoke `UXS-01MAMNVJ28SX6GH6999DXPCGXH`: персона успешно загружена для рабочего find-and-edit-task при 120x40, получены initial snapshot и все 5 criteria, корректный finish сохранил `RPT-01MAMNVJ28SX6GH6999DXPCGXH` без действий и находок (goal_achieved=false намеренно для smoke). `tasking_validate`: valid=true. Код: commit 948a4a6 Add software engineer UX persona.'
created_at: 2026-12-18T14:10:14.954583866Z
updated_at: 2026-12-24T18:44:23.4267482Z
completed_at: 2026-12-24T18:44:23.4267482Z
reopened_at: null
deleted_at: null
---

Добавить `.tasking/ux/personas/software-engineer.yaml`. Цели: выполнять повседневные циклы create/search/edit/complete, навигацию по зависимостям, выбор работы, чтение документов, diagnostics и ACP без знания внутреннего устройства. Оценивать эффективность клавиатуры и мыши, ясность ошибок, сохранение контекста и количество лишних действий; использовать только подсказки текущего snapshot, а не запомненные bindings. Проверить персону на существующем рабочем сценарии.
