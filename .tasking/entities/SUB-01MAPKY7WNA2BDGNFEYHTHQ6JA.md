---
schema: 1
id: SUB-01MAPKY7WNA2BDGNFEYHTHQ6JA
kind: subtask
title: 'Baselines: complete-reopen-hierarchy, delete-confirm-cancel'
priority: 20
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: |-
    Оба baseline созданы (persona newcomer, 120x40, copy_snapshots=true, авто-коммиты MCP-сервера):

    1. complete-reopen-hierarchy — сессия UXS-01MAPM0997SVDXFR0R51VFJR9F, отчёт RPT-01MAPM0997SVDXFR0R51VFJR9F (31 шаг, 13/13 критериев, 0 находок). Baseline: .tasking/ux/baselines/complete-reopen-hierarchy.{json,md} (коммит 5da4885). Replay: 31/31, finished, все критерии same:true.

    2. delete-confirm-cancel — сессия UXS-01MAPMFBKQ0XSPW0XBD3PFFX8F, отчёт RPT-01MAPMFBKQ0XSPW0XBD3PFFX8F (25 шагов). Baseline: .tasking/ux/baselines/delete-confirm-cancel.{json,md} (коммит ec90be9). Replay: 25/25, finished, все критерии same:true. goal_achieved=false: критерий trash_preserves_child продуктом не выполняется.

    Найдены и оформлены баги (коммиты c3abd75, a93310b):
    - BUG-01MAPMJ7MMK0GBX9CA9DMZDWEZ (high): область нажатия Delete в модале подтверждения перекрывает Cancel — промах подтвердил удаление (FND-000001).
    - BUG-01MAPMW4XQQCB84K49XBZRZVB1 (medium): trash не показывает дочерние soft-deleted записи ветки (FND-000002).

    Проверки: оба baseline проходят tasking_ux_replay без ошибок несовместимости версий; git-рабочее дерево чисто. Известная слабость evaluator (BUG-01MAPJ912BP5M7QQ4JWB09T27S) проявилась: часть критериев с evidence получила failed по аналогичной механике.
created_at: 2026-12-25T12:48:44.949704724Z
updated_at: 2026-12-25T13:05:42.119365243Z
completed_at: 2026-12-25T13:05:42.119365243Z
reopened_at: null
deleted_at: null
---

Прогнать и сохранить baselines (persona newcomer, 120x40) для сценариев:

- complete-reopen-hierarchy (max 120 шагов: x с проверкой required-result ошибок, edit form с Result, каскадное завершение/восстановление иерархии)
- delete-confirm-cancel (max 90 шагов: модаль подтверждения, Cancel/Esc, soft delete, trash, restore со стабильным ID)

Для каждого: tasking_ux_start → довести до finished → tasking_ux_save_baseline (copy_snapshots) → авто-коммит .tasking/ux/baselines/<name>.{json,md}. Находки оформлять багами под task TSK-01MAP2QHH9V7GH7TKY7PVYYYC5, не прерывая запись baseline.

## Проверки

Каждый baseline проходит tasking_ux_replay без ошибок несовместимости версий; git-рабочее дерево чисто после коммита.
