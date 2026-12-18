---
schema: 1
id: TSK-01MA25YHVPV3RQ3JCZTWC552CN
kind: task
title: Добавить персоны и три базовых UX-сценария
priority: 52
parent: STO-01MA25S33S81PE80JBW03VK3R8
created_at: 2026-12-17T14:19:26.454953146Z
updated_at: 2026-12-18T09:51:36.000626667Z
completed_at: 2026-12-18T09:51:36.000626667Z
deleted_at: null
---

Создать версионируемые определения newcomer и experienced, а также сценарии create-first-task, find-and-edit-task и change-theme с fixtures и критериями успеха.

Поддержать запуски 120x40 и 80x24. В create-first-task включить создание epic/story/task и восстановление после ошибочного приоритета. В find-and-edit-task включить fuzzy-поиск, переход к дереву, редактирование и завершение. В change-theme проверить Apply session и сохранение в проект.

## Критерии готовности
- Все определения проходят строгую загрузку и валидацию.
- Fixtures создаются через service.Service и дают предсказуемое начальное состояние.
- Критерии успеха проверяются по наблюдаемому состоянию TUI.
