---
schema: 1
id: BUG-01MAQP3A02WW0FT7GY711ME3MM
kind: bug
title: 'Поиск: grouped-вид обрезает заголовки, пустые заголовки групп и пустой Preview'
priority: 10
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
created_at: 2026-12-25T22:45:42.530001488Z
updated_at: 2026-12-25T22:45:42.530001488Z
completed_at: null
reopened_at: null
deleted_at: null
---

Найдено в UX-сценарии search-group-sort (report RPT-01MAQMK39C0K25R1R137WNSX9P, сессия UXS-01MAQMK39C0K25R1R137WNSX9P, 120x40, en-US).

При включённой Group (kind/state/priority/parent) в таблице результатов поиска:
1. Заголовки групп для kind/state/priority рендерятся пустыми строками — подпись группы (kind, state, значение priority) не отображается, видны только пустые separator-строки (шаги 67, 69, 71).
2. Когда выделение стоит на строке заголовка группы, панель Preview пустая (value таблицы указывает на строку-заголовок, но preview не заполняется) — шаги 67, 69, 71.
3. При Group=parent заголовки сущностей обрезаются до 1–2 символов («task Al» вместо «Alpha result») при ширине терминала 120 — шаги 16–21.

Ожидаемое поведение: заголовок группы показывает значение ключа группировки; preview показывает выбранную сущность; названия сущностей не обрезаются при достаточной ширине.
