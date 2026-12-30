---
schema: 1
id: TSK-01MB12XTQVZ7E9VKVX0SX0C1JN
kind: task
title: Baseline find-and-edit-task и move-entity записаны из падающих прогонов (критерии preview_follows_result и target_task_option)
priority: 50
parent: STO-01MAP2PKZFNPBYYS74VSK9Q2MV
created_at: 2026-12-29T14:23:04.443761065Z
updated_at: 2026-12-30T19:35:18.695801068Z
completed_at: 2026-12-30T19:35:18.695801068Z
reopened_at: null
deleted_at: null
---

## Наблюдаемое (агент, 2026-12-29, при обновлении baselines для BUG-01MAYNGZ4Y1Q9VW1M3B113Q3WN)

Два сценария имеют критерии, которые не достигаются УЖЕ В ЗАПИСАННЫХ baseline (source_goal_achieved=false), и replay их воспроизводит:

1. **find-and-edit-task** (baseline RPT-01MB0T7WF8B6WW143SHE49Y4KV): критерий `preview_follows_result` — baseline_achieved=false и в свежем replay RPT-01MB12QKJ8G596ZWWBBC1W2PD9; goal_achieved=false в обоих.
2. **move-entity** (baseline RPT-01MB0TVSCZC4KQRDBT7A9TSENS): критерий `target_task_option` — baseline_achieved=false и в свежем replay RPT-01MB12R3KENSF59H47JMYVY9P4; goal_achieved=false в обоих.

Дивергенции НЕТ (current == baseline, compare без regressed/new), но baseline'ы этих сценариев записаны из «упавших» прогонов: инвариант «baseline = успешный эталон» нарушен, `tasking_ux_compare` не сигнализирует о деградации этих критериев (fail→fail считается unchanged).

## Требуемое

- Форензика: почему критерии не достигались уже при записи baseline (недостижимая формулировка критерия, изменение поведения до записи, проблема записи?). Проверить сценарные yaml (find-and-edit-task.yaml, move-entity.yaml) и историю записей.
- Починить формулировку/достижимость критериев либо само поведение TUI; перезаписать оба baseline из свежих finished-прогонов с goal_achieved=true.
- Проверить остальные baseline на source_goal_achieved=false (полный список: tasking_search по baseline-файлам, поле goal в JSON) — привести все к инварианту goal_achieved=true.

## Проверки

- replay/compare обоих сценариев: goal_achieved=true, criteria same, без regressed/new.
- Стандартные проверки не требуются (изменения .tasking/ux ресурсов и/или сценариев).
