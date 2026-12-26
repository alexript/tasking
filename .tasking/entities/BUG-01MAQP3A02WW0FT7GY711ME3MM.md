---
schema: 1
id: BUG-01MAQP3A02WW0FT7GY711ME3MM
kind: bug
title: 'Поиск: grouped-вид обрезает заголовки, пустые заголовки групп и пустой Preview'
priority: 10
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: |-
    Исправлено в internal/tui/search.go (renderResults, groupField, groupHeaderLabel):
    1. Пустые заголовки групп: текст "["+key+"]" интерпретировался tview как цветовой тег (например, [blocked] → ColorDefault). Теперь заголовок экранируется через tview.Escape, подпись группы всегда видна ([epic], [blocked], [high] и т.д.).
    2. Пустой Preview: renderResults безусловно выбирал строку 1, которая в grouped-виде — строка заголовка группы. Теперь выбирается первая строка результата; все ячейки строки заголовка помечены SetSelectable(false), выделение на них не встаёт.
    3. Обрезка названий при Group=parent: в заголовок группы подставлялся 33-символьный ID родителя, раздувавший колонку Kind. Теперь для parent-групп показывается название родителя (с MaxWidth 24 у заголовка), kind/state — локализованные метки.

    Тест TestSearchGroupHeaderClearsPreview (фиксировал багованное поведение) переписан в TestSearchGroupHeaderRendersLabelAndSelectsFirstResult: проверяет экранированный заголовок для kind и parent, не-selectable строку заголовка и выбор первого результата с непустым Preview. go test ./... и go test -race (кроме известной гонки BUG-01MAQ7F97ESREEPTJA8EWE0CN1), go vet, go build — зелёные.

    Проверено через UX-сценарий search-group-sort на пересобранном бинарнике (сессия UXS-01MARFYQ95B99WMS92PYJPKSWF, report RPT-01MARFYQ95B99WMS92PYJPKSWF): group_parent/kind/state/priority — заголовки видны, названия полные, Preview заполнен. Baseline search-group-sort перезаписан из свежего прогона, replay 15/15 критериев без ошибок.
created_at: 2026-12-25T22:45:42.530001488Z
updated_at: 2026-12-26T06:38:10.167101393Z
completed_at: 2026-12-26T06:38:10.167101393Z
reopened_at: null
deleted_at: null
---

Найдено в UX-сценарии search-group-sort (report RPT-01MAQMK39C0K25R1R137WNSX9P, сессия UXS-01MAQMK39C0K25R1R137WNSX9P, 120x40, en-US).

При включённой Group (kind/state/priority/parent) в таблице результатов поиска:
1. Заголовки групп для kind/state/priority рендерятся пустыми строками — подпись группы (kind, state, значение priority) не отображается, видны только пустые separator-строки (шаги 67, 69, 71).
2. Когда выделение стоит на строке заголовка группы, панель Preview пустая (value таблицы указывает на строку-заголовок, но preview не заполняется) — шаги 67, 69, 71.
3. При Group=parent заголовки сущностей обрезаются до 1–2 символов («task Al» вместо «Alpha result») при ширине терминала 120 — шаги 16–21.

Ожидаемое поведение: заголовок группы показывает значение ключа группировки; preview показывает выбранную сущность; названия сущностей не обрезаются при достаточной ширине.
