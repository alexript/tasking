---
schema: 1
id: TSK-01MA4Q88T2DN7752EQ4ZZZA4FH
kind: task
title: Сценарий удалённых и пустых результатов
priority: 630
parent: STO-01MA4Q5MNW86XXBD92KH62YM47
result: 'Добавлен `.tasking/ux/scenarios/search-deleted-empty.yaml` (version 1): Active task и soft-deleted Deleted task с описаниями. Цель покрывает скрытие по умолчанию, Include deleted и state=deleted, Preview и открытие со стабильным TSK- ID, запрос без совпадений и явный empty state без stale selection, очистку запроса и reset filters. 10 criteria проверяют default/include/state visibility, deleted Preview/Details, empty Results, восстановление Active и entity_count=4. Актуальный StartUXDriver в тестах проектных ресурсов загружает fixture на 120x40 и 80x24; tasking_validate valid=true. Код: commit 6ab2b21 Add deleted and empty search UX scenario.'
created_at: 2026-12-18T14:00:19.522763022Z
updated_at: 2026-12-24T20:12:59.5442713Z
completed_at: 2026-12-24T20:12:59.5442713Z
reopened_at: null
deleted_at: null
---

Добавить `search-deleted-empty`: удалённые сущности скрыты по умолчанию, появляются при Include deleted или state=deleted и открываются с корректными Details. Проверить запрос без совпадений, понятное пустое состояние, очистку запроса и отсутствие ложного выбора прежнего результата.
