---
schema: 1
id: TSK-01MA4Q951R8Y22AZ43W6JYMBY8
kind: task
title: Сценарий ограничений и пустого списка работы
priority: 630
parent: STO-01MA4Q5MSAED2VSSC8QDD33X6T
result: 'Добавлен `.tasking/ux/scenarios/ready-work-empty-refresh.yaml` (version 1): 8 entities, где parents, ready subtask, blocked/done/deleted и hidden child не входят в Ready Work, поэтому начальный список пуст. Цель покрывает empty state без stale selection, managed external завершение Blocking subtask с required result, появление ready Dependent task и автоматическое завершение parent, локальное и внешнее изменение priority с обновлением порядка/explanation, Enter и возврат empty после завершения. 8 criteria проверяют начальный и повторный empty, unblock, local/external refresh, открытие, Esc focus и entity_count=8. Актуальный StartUXDriver загружает fixture на 120x40 и 80x24; tasking_validate valid=true. Код: commit ac02784 Add ready work refresh UX scenario.'
created_at: 2026-12-18T14:00:48.44092755Z
updated_at: 2026-12-24T20:18:08.3491426Z
completed_at: 2026-12-24T20:18:08.3491426Z
reopened_at: null
deleted_at: null
---

Добавить `ready-work-empty-refresh`: исключаются parents, subtasks не рассматриваются как parents, done/deleted/blocked и сущности под завершённым/удалённым предком. Проверить пустое состояние, появление работы после снятия блокировки и обновление порядка после локального и управляемого внешнего изменения.
