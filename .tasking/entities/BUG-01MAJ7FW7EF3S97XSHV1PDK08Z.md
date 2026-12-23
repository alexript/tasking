---
schema: 1
id: BUG-01MAJ7FW7EF3S97XSHV1PDK08Z
kind: bug
title: Заголовок формы назначения показывает mode.epic-group-form
priority: 510
parent: TSK-01MA4X7JVPYT7RKY4EKW0HY91G
created_at: 2026-12-23T19:54:13.6143394Z
updated_at: 2026-12-23T19:54:13.6143394Z
completed_at: null
reopened_at: null
deleted_at: null
---

При проверке кадров демо после открытия `M` заголовок приложения содержит `mode.epic-group-form` вместо локализованного `epic group`.

Причина: ShowEpicGroupAssignment открывает страницу `epic-group-form`, а в коммите 7db6661 добавлен ключ `mode.group-assignment`, который setMode не использует.

Исправление: переименовать ключ через `localetl rename mode.group-assignment mode.epic-group-form` во всех локалях и добавить проверку Header в SimulationScreen-тест формы.
