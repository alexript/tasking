---
schema: 1
id: TSK-01MA4Q88MYEJEPTABSS0GM17BY
kind: task
title: Сценарий открытия результата поиска
priority: 620
parent: STO-01MA4Q5MNW86XXBD92KH62YM47
result: 'Обновлён `find-and-edit-task` до version 3. Цель теперь покрывает актуальный Preview, открытие Results клавиатурой и мышью в нужную ветвь, Esc и возврат focus в search.query, прямой Enter из search.query по находке `RPT-01MA4PDJX9AS00VVAQ5FJ0RACX`, затем edit/complete со стабильным ID и p20. Добавлены 5 observable criteria: preview_follows_result, escape_restores_query_focus, query_enter_opens_result, keyboard_result_opens_branch и mouse_result_opens_branch; всего 10 criteria. Smoke `UXS-01MAMS1J7AX6NGA027YE5MGK8Z` успешно загрузил v3 и все criteria, корректный finish сохранил `RPT-01MAMS1J7AX6NGA027YE5MGK8Z` без действий. Проверки проектных ресурсов, hierarchy criteria и tasking_validate проходят. Код: commit ae53d16 Expand search result UX coverage.'
created_at: 2026-12-18T14:00:19.358250575Z
updated_at: 2026-12-24T19:40:22.2834587Z
completed_at: 2026-12-24T19:40:22.2834587Z
reopened_at: null
deleted_at: null
---

Развить `find-and-edit-task`: помимо редактирования и завершения проверить переход из Results в нужную ветвь дерева клавиатурой и мышью, актуальный Preview, Esc и возврат фокуса. Добавить регрессионный критерий для Enter непосредственно из `search.query` по находке `RPT-01MA4PDJX9AS00VVAQ5FJ0RACX`.
