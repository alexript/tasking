---
schema: 1
id: SUB-01MAPWP73QNWNBDGC40P1ZQWK2
kind: subtask
title: Обновить UX baselines и tape/GIF для изменённых форм
priority: 30
parent: TSK-01MAPR05HCX0CKBRJKKQJGDSSQ
depends_on:
    - SUB-01MAPWNQV16M108VSXCGDK8MVW
    - SUB-01MAPWNZ9NEPXAH8Q1CE4Q923B
created_at: 2026-12-25T15:21:39.191449912Z
updated_at: 2026-12-25T15:21:44.519503375Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Что сделать

Изменение вида форм затрагивает наблюдаемое поведение TUI:

- Определить затронутые UX-сценарии/baselines (`.tasking/ux/baselines`) по правилам AGENTS.md.
- Перезапустить затронутые сценарии через tasking_ux_replay и обновить их baselines через tasking_ux_save_baseline из свежего завершённого прогона.
- Перезаписать затронутые tape/GIF (docs/images/*.tape → vhs) по правилу Interface demo GIF; проверить ссылки в README.md и главах docs.

## Проверки

Все затронутые baselines актуальны; tape проигрываются vhs без сбоев; ссылки на gif в markdown валидны.

## Критерий готовности

Регрессионный детектор UX baselines не даёт ложных диффов по изменённым формам; зависит от SUB-01MAPWNQV16M108VSXCGDK8MVW и SUB-01MAPWNZ9NEPXAH8Q1CE4Q923B.
