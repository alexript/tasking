---
schema: 1
id: TSK-01MASDQCP0VM2DRPCZXW3DFJ4D
kind: task
title: Перезаписать baseline settings-display после добавления клавиш в Help (6d0ecff)
priority: 20
parent: STO-01MAP2PKZFNPBYYS74VSK9Q2MV
result: 'Выполнено. Бинарник пересобран (go install .) и MCP-сервер перезапущен на свежем коде (server_info: e20fe30, не stale). Сценарий settings-display прогнан интерактивно (tasking_ux_start/action/finish, persona newcomer, 120x40, en-US): Nerd Font auto/never/always по очереди выбраны и применены через Apply session (auto без NERDFONT и never — текстовые маркеры и прямоугольные рамки; always — иконки и скруглённые рамки), scrollbars переключены off→on, пропорции дерева [ ] проверены, осмотрены main, Search, Documents, Help (столбец клавиш по 6d0ecff), форма создания, а также main на 80x24. Сохранение в project scope («Settings saved»). Все 9 критериев достигнуты, находок нет (report RPT-01MASJCSPGZCRJAEHNMVHPC80K, 51 шаг). Новый baseline сохранён через tasking_ux_save_baseline settings-display (заменил прежний, авто-коммит 172574c). Проверки: tasking_ux_replay нового baseline — все 9 критериев same, без ошибок несовместимости версий; tasking_ux_compare старого (RPT-01MASCSFFV2EJX9R4Z2BAED1MF) и нового отчётов — обе старые находки settings-display в статусе fixed (это дефект Help, исправленный 6d0ecff), new=0, regressed=0, несовместимостей нет. Замечание: сервер снова стал stale по формальному признаку (авто-коммит записи baseline сдвинул HEAD), поведенчески это не влияет.'
created_at: 2026-12-26T14:57:52.320771685Z
updated_at: 2026-12-26T16:37:08.023434441Z
completed_at: 2026-12-26T16:37:08.023434441Z
reopened_at: null
deleted_at: null
---

## Контекст

Baseline `.tasking/ux/baselines/settings-display` записан 2026-12-26 из отчёта RPT-01MASCSFFV2EJX9R4Z2BAED1MF (сессия UXS-01MASCSFFV2EJX9R4Z2BAED1MF). Сразу после его записи коммитом 6d0ecff в экран Help добавлен столбец клавиш (фикс BUG-01MASD6K456AECY8KQA2RP4S67): строки списка действий теперь «id + keys + label» вместо «id + label». Сценарий settings-display открывает Help (шаг 32 отчёта), поэтому replay/compare этого baseline против текущего TUI будет давать ложные расхождения.

## Что сделать

- Пересобрать бинарник и перезапустить MCP-сервер (текущий сервер stale: бинарник 52556af, HEAD 6d0ecff; tasking_ux_save_baseline отклонит запись без allow_stale_server).
- Прогнать сценарий settings-display (persona newcomer, 120x40) через tasking_ux_start/action/finish на свежем коде.
- Сохранить новый baseline через tasking_ux_save_baseline settings-display (заменив прежний); коммит обновлённых .tasking/ux/baselines/settings-display.{json,md} произойдёт автоматически.
- Новые находки (если появятся) — багами под TSK-01MAP2QHH9V7GH7TKY7PVYYYC5.

## Проверки

tasking_ux_replay нового baseline проходит без ошибок несовместимости версий; tasking_ux_compare старого и нового отчётов показывает различия только в экране Help (столбец клавиш).
