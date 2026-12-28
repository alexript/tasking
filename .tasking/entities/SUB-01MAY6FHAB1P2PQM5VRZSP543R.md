---
schema: 1
id: SUB-01MAY6FHAB1P2PQM5VRZSP543R
kind: subtask
title: Фокус и скроллбары ReadyScreen
priority: 20
parent: TSK-01MAY0N7C36QTZD9H4JYAX4KZ6
result: 'ReadyScreen получил Tab/Backtab между таблицей и Details, с сохранением Esc/Enter/Up/Down. Details использует штатные TextView Up/Down/PgUp/PgDn/Home/End при фокусе. Добавлены общие verticalScrollbarThumb и drawVerticalPanelScrollbar: `┃` рисуется на правой рамке без уменьшения содержимого, позиция вычисляется из Table.GetOffset/GetRowCount и TextView.GetScrollOffset/WordWrap. Оба scrollbar зависят от текущего Config.Bool("scrollbars"). detailsPanel получил optional provider, остальные экраны без него не меняются; scrollableTextArea переиспользует общие метрики. SimulationScreen тесты 120×40/80×24 покрывают длинное описание и 60 дополнительных задач, видимость обеих полос, выбор Down/Up, Tab/Backtab, Down+PgDn, Home, mouse wheel, scrollbars=false; отдельный тест проверяет скрытие при помещающемся содержимом. Коммит 585c335 (`feat(tui): make ready work details scrollable`). Полные go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84.7%.'
created_at: 2026-12-28T11:27:27.051738236Z
updated_at: 2026-12-28T11:48:03.678432636Z
completed_at: 2026-12-28T11:48:03.678432636Z
reopened_at: null
deleted_at: null
---

Добавить Tab/Backtab между таблицей и Details, клавиатурную прокрутку Details и вертикальные скроллбары обеих панелей с учётом scrollbars. SimulationScreen 120×40/80×24: длинное описание и список, границы прокрутки, выбор в таблице, scrollbars=false, мышь. Не менять домен/service/control_id.

<!-- tasking-decompose:fingerprint=d01bfe1c22cb7b413d3d322fd0d26e82ea5605af2c5ab23b959fb43eb43ecd7a:index=0 -->
