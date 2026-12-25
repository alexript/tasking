---
schema: 1
id: SUB-01MAPKYZKRSZKQGNAQS1EV3EXQ
kind: subtask
title: 'Baselines: dependencies-validation, dependency-readiness'
priority: 22
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
depends_on:
    - BUG-01MAQFAX8VVFDTJ78QSBB790RF
result: |-
    Оба baseline записаны (persona newcomer, 120x40, en-US; пиннинг локали подтверждён — интерфейс на английском во всех снапшотах).

    1. dependencies-validation: сессия UXS-01MAQGAVR9K9H0827J7RMQ8JTY, отчёт RPT-01MAQGAVR9K9H0827J7RMQ8JTY, 59 шагов, 10/10 критериев, goal_achieved=true. Самоссылка, прямой и транзитивный циклы, ошибка контейнера (story cannot have dependencies) — все отклонены с видимым Error: и сохранением связей; редактор оставался usable, возврат в main. Replay без ошибок версий, все критерии same:true. Baseline: .tasking/ux/baselines/dependencies-validation.{json,md} (copy_snapshots), авто-коммит 1e7d248.

    2. dependency-readiness: сессия UXS-01MAQGYXW4P0HXB289M5PXECBQ, отчёт RPT-01MAQGYXW4P0HXB289M5PXECBQ, 28 шагов, 10/10 критериев, goal_achieved=true. x на blocked-задаче отклонён (entity has unfinished dependencies); результаты «Subtask finished»/«Bug fixed» сохранены через форму; partial completion оставила blocked; после обеих done — ready; x завершил (цепочка auto-complete), повторный x открыл с видимым «Reopened at:»; 6 сущностей сохранены. Replay чистый (same:true по всем критериям). Baseline: dependency-readiness.{json,md} (copy_snapshots), авто-коммит b59d334.

    Находки (2 medium-бага под TSK-01MAP2QHH9V7GH7TKY7PVYYYC5, авто-коммиты 62fdc61/6aa5c25):
    - BUG-01MAQGYK33G5EVMKHYAY5DD67S: ошибки валидации зависимостей показывают сырые ID вместо заголовков сущностей.
    - BUG-01MAQGYKBADC5WYJPXE53RQ0EY: r-remove при фокусе в панели Candidates удаляет скрытую выбранную строку Current dependencies.

    Замечание по кандидатам: удалённые сущности из кандидатов исключены, done-кандидаты присутствуют (Done candidate виден в списке) — соответствует текущей политике UI. Рабочее дерево чисто после авто-коммитов.
created_at: 2026-12-25T12:49:09.24049291Z
updated_at: 2026-12-25T21:22:51.320154728Z
completed_at: 2026-12-25T21:22:51.320154728Z
reopened_at: null
deleted_at: null
---

Прогнать и сохранить baselines (persona newcomer, 120x40) для сценариев:

- dependencies-validation (max 120 шагов: отказ self-dependency, direct/transitive cycle с сохранением связей, ошибки для epic/story, фильтр done/deleted кандидатов)
- dependency-readiness (проверка readiness/blocked состояний через зависимости)

Для каждого: tasking_ux_start → довести до finished → tasking_ux_save_baseline (copy_snapshots) → авто-коммит .tasking/ux/baselines/<name>.{json,md}. Находки оформлять багами под task TSK-01MAP2QHH9V7GH7TKY7PVYYYC5, не прерывая запись baseline.

## Проверки

Каждый baseline проходит tasking_ux_replay без ошибок несовместимости версий; git-рабочее дерево чисто после коммита.
