---
schema: 1
id: TSK-01MA4QB9NSZQDDKQDA3B1TY08N
kind: task
title: Сценарий Nerd Font и отображения дерева
priority: 640
parent: STO-01MA4Q5N508CB9YWBZ4XSR947Q
result: 'Добавлен `.tasking/ux/scenarios/settings-display.yaml` (version 1): Nerd Font auto/never/always с NERDFONT=1, централизованные иконки и rounded borders, возврат text markers/rectangular borders, scrollbars on/off, `[`/`]` для tree proportions, Apply session и Save на main/Search/Documents/Help/dialogs/forms при 120x40/80x24. 9 criteria проверяют режимы, checkbox, Apply/Save, читабельность и доступность дерева/dialogs и entity_count=4. Актуальный StartUXDriver загружает сценарий на обоих размерах; tasking_validate valid=true. Код: commit 4ebca15 Add display settings UX scenario.'
created_at: 2026-12-18T14:01:58.713361383Z
updated_at: 2026-12-24T21:00:43.3684405Z
completed_at: 2026-12-24T21:00:43.3684405Z
reopened_at: null
deleted_at: null
---

Добавить `settings-display`: Nerd Font auto/never/always с учётом `NERDFONT=1`, централизованные иконки и rounded borders, возврат текстовых маркеров и прямоугольных рамок. Проверить scrollbars on/off и параметры дерева через Apply session и Save на всех основных экранах.
