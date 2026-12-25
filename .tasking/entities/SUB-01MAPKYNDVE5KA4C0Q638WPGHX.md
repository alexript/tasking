---
schema: 1
id: SUB-01MAPKYNDVE5KA4C0Q638WPGHX
kind: subtask
title: 'Baselines: move-entity, dependencies-edit'
priority: 21
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: |-
    Оба baseline записаны (persona newcomer, 120x40, copy_snapshots) и проверены replay без ошибок несовместимости версий; git-дерево чисто (авто-коммиты сервера).

    1) move-entity (48 шагов, RPT-01MAPQ0V58RCARF74BXQH7PGY7): все 14 критериев проверены; 11 passed по оценке эвалютора, 3 (task_moved/subtask_moved/bug_moved) ложно failed — эвалютор читает value контрола main.entities (только ID выбранной сущности), оформлен баг BUG-01MAPR1RGWWQX88ENTHAQ9BBAF. Находки: BUG-01MAPR2R8AVWT2MT774VDGVWMK (done-родитель в выпадающем списке move-формы), BUG-01MAPR2RH72PK3YD8YW2S3C995 (нет индикатора dropdown у селектора). Baseline: .tasking/ux/baselines/move-entity.{json,md}.

    2) dependencies-edit (64 шага, RPT-01MAPR52Y522BYC026VVDT25D2): 11/11 критериев passed. Находки: BUG-01MAPSYCY5GYWVP3HMNMFM4CSQ (клавиатурное добавление не работает после фильтрации), BUG-01MAPSYD78694QXJA3A52Y2X16 (буквы a/r перехватываются шорткатами при вводе фильтра — silent data loss, приоритет 30), BUG-01MAPSYDFCKMW7HBV7NF1D5MSN (клик по Current удаляет не ту запись, приоритет 30), BUG-01MAPSYDQSK4QE757WSAPGKDTX (d не доходит до блокирующей зависимости и не циклит). Baseline: .tasking/ux/baselines/dependencies-edit.{json,md}.
created_at: 2026-12-25T12:48:58.811847988Z
updated_at: 2026-12-25T14:36:40.580702529Z
completed_at: 2026-12-25T14:36:40.580702529Z
reopened_at: null
deleted_at: null
---

Прогнать и сохранить baselines (persona newcomer, 120x40) для сценариев:

- move-entity (max 100 шагов: m между валидными родителями, Esc-отмена, недоступность invalid/done/deleted родителей, стабильность ID)
- dependencies-edit (max 90 шагов: редактор D, fuzzy-фильтр кандидатов, Enter/a добавление, r удаление, d/b навигация)

Для каждого: tasking_ux_start → довести до finished → tasking_ux_save_baseline (copy_snapshots) → авто-коммит .tasking/ux/baselines/<name>.{json,md}. Находки оформлять багами под task TSK-01MAP2QHH9V7GH7TKY7PVYYYC5, не прерывая запись baseline.

## Проверки

Каждый baseline проходит tasking_ux_replay без ошибок несовместимости версий; git-рабочее дерево чисто после коммита.
