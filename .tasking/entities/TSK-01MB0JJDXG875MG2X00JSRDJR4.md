---
schema: 1
id: TSK-01MB0JJDXG875MG2X00JSRDJR4
kind: task
title: Перезаписать устаревший baseline ready-work-empty-refresh
priority: 40
parent: STO-01MAP2PKZFNPBYYS74VSK9Q2MV
created_at: 2026-12-29T09:37:13.648410216Z
updated_at: 2026-12-29T09:37:13.648410216Z
completed_at: null
reopened_at: null
deleted_at: null
---

Baseline .tasking/ux/baselines/ready-work-empty-refresh записан 2026-12-27 (коммит 4d52bfc) и не переизаписывался после изменения наблюдаемого вида ReadyScreen: 585c335 добавил Tab/Backtab-фокус, клавиатурную прокрутку Details и вертикальные скроллбары обеих панелей (настройка scrollbars), а затем — футер «Enter open · Tab focus · Esc close» (ключ tui.ready_footer, задача TSK-01MAY0N7C36QTZD9H4JYAX4KZ6). Baseline ready-work-ranking уже обновлён (RPT-01MB0J2NYRGFW0KEF66Z7R3X07); empty-refresh остался со старым снимком, и его replay/compare будет давать ложные расхождения.

## Требуемое

- Прогнать сценарий ready-work-empty-refresh (persona newcomer, locale en-US, 120×40) на актуальном бинарнике, завершить с tasking_ux_finish (goal_achieved) и перезаписать baseline через tasking_ux_save_baseline; проверить tasking_ux_replay/tasking_ux_compare без регрессий.
- Перед прогоном проверить tasking_server_info на server_stale (пересобрать/перезапустить MCP-процесс при необходимости).
- Если сравнение вскроет изменения в критериях сценария — согласовать их версии отдельным шагом.

## Проверки

- replay/compare против нового baseline без regressed/new.
- Стандартные проверки не требуются (изменение только .tasking/ux ресурсов, коммитит сервер).

## Влияние

Низкое-среднее: устаревший baseline превращает compare в источник ложных diff для одного из двух ready-сценариев.
