---
schema: 1
id: TSK-01MB0V3HX253NQXB0NM7VRA72F
kind: task
title: Перезаписать устаревшие baseline search-entity-filters и trash-restore
priority: 40
parent: STO-01MAP2PKZFNPBYYS74VSK9Q2MV
created_at: 2026-12-29T12:06:23.394287416Z
updated_at: 2026-12-31T00:37:07.210630546Z
completed_at: 2026-12-31T00:37:07.210630546Z
reopened_at: 2026-12-30T22:43:58.728879147Z
deleted_at: null
---

## Контекст (обнаружено 2026-12-29 при перезаписи baselines после изменения вида форм)

При replay двух baseline на актуальном бинарнике (HEAD 7a49003 + рабочее дерево) критерии дивергируют от записанных, причём обе дивергенции НЕ связаны с изменением форм (воспроизводятся на чистом HEAD):

1. **search-entity-filters** (baseline RPT-01MB0P80J6DE7FKEY4M2XP9QEG): replay RPT-01MB0T83KEA6E6PY9GW6M6XP6Q — критерий parent_filter: baseline achieved («Child subtask»), replay — нет. Причина (форензика по архивам отчётов): recorded-клики хранят coarse control_id `search.filters` (hit-testing разрешает клик по полю в ЦЕЛИКОВУЮ форму-панель) + координаты. injectClick (internal/tui/ux_input.go:42-77) при резолве control_id привязывает клик к ЦЕНТРУ примитива контрола (ux_input.go:112: `return x + width/2, y + height/2`) и дополнительно делает SetFocus(primitive). Для coarse-контрола «вся форма» центр — произвольная строка (в текущей форме — «Updated from (RFC3339)»), записанная точка клика теряется: текст parent-ID попадает в поле даты → «Invalid updated date range», фильтр не применяется. До появления адаптера search.filters клики fallback'ились на записанные координаты и попадали в нужное поле — механизм изменился ПОСЛЕ записи baseline.
2. **trash-restore** (baseline RPT-01MASKFHEJ45EBVCDPE84VR2K2, 2026-12-26): финальный экран расходится с текущим деревом (старый формат строк дерева «epic · open p0» против текущего «╰──… p0 EPI OPN», шаги с сырыми координатами), критерий parent_restored не достигается.

## Требуемое

- Прогнать оба сценария ИНТЕРАКТИВНО свежими finished-прогонами (tasking_ux_start/action/finish, persona newcomer, en-US, 120×40; для search-entity-filters — клики по точным контролам с координатами, а не по центру формы) и перезаписать baselines через tasking_ux_save_baseline.
- Перед прогонами: tasking_server_info (server_stale=false), при необходимости пересобрать/перезапустить MCP-процесс.
- Смежный баг о механике center-binding — см. дочерний баг этой задачи.

## Проверки

- replay/compare новых baselines без regressed/new; критерии сценариев согласованы с текущим TUI.
- Стандартные проверки не требуются (изменения только .tasking/ux ресурсов).
