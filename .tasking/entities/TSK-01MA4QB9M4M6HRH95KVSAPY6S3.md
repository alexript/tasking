---
schema: 1
id: TSK-01MA4QB9M4M6HRH95KVSAPY6S3
kind: task
title: Сценарий настройки горячих клавиш
priority: 640
parent: STO-01MA4Q5N508CB9YWBZ4XSR947Q
result: 'Добавлен `.tasking/ux/scenarios/settings-keybindings.yaml` (version 1): Keys YAML с entity.create=C, entity.delete=Delete и search.open=[/,f]. Цель покрывает Apply, footer/Help и использование C/f, Save внутри isolated project, конфликт search.open=s с settings.open и удаление последнего binding entity.create=[] с понятной ошибкой, сохранением формы/валидных bindings и прежних действий. 12 criteria проверяют editor, три формы bindings, Apply/Help, обе ошибки, сохранение формы, main tree и entity_count=3. Актуальный StartUXDriver загружает сценарий на 120x40/80x24; tasking_validate valid=true. Код: commit 997b951 Add key binding settings UX scenario.'
created_at: 2026-12-18T14:01:58.660978001Z
updated_at: 2026-12-24T20:58:51.7009049Z
completed_at: 2026-12-24T20:58:51.7009049Z
reopened_at: null
deleted_at: null
---

Добавить `settings-keybindings`: задать single-character, tcell key name и список bindings, применить и проверить новые подсказки/действия в Help. Отдельно проверить отказ конфликтующих клавиш и удаления последнего binding с понятной ошибкой, сохранением формы и прежних действий.
