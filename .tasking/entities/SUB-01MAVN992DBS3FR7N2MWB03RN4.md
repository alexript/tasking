---
schema: 1
id: SUB-01MAVN992DBS3FR7N2MWB03RN4
kind: subtask
title: TUI-экран редактора личного слоя логики
priority: 20
parent: TSK-01MAVE0VDNVZ6F961Q8NNYK5S2
depends_on:
    - SUB-01MAVN8QMDYKJ5G8ANJPPSRN7G
result: 'TUI-редактор личного слоя реализован (коммит bc5ad9f). Код: internal/tui/logic_editor.go — LogicEditorScreen на tview.TextArea; из списка исходников Enter на файле личного слоя открывает редактор (OpenEntry маршрутизирует: personal → редактор, base/project → read-only просмотр). Сохранение Ctrl+S через Service.SaveLogicSource с expected-version lock (версия снимается с диска при открытии; внешняя правка после открытия → version conflict в статус, файл не затирается — покрыто тестом). Esc возвращает к списку (подтверждение потери несохранённых правок — отдельная задача TSK-01MAVE0VSJ1ZRF64HJWN56Y21N). Read-only просмотр base/project обзавёлся клавишей c: копия в личный слой как create-only стартовая точка (конфликт имени → ошибка в статус, без затирания) с немедленным открытием копии в редакторе и обновлением списка. Редактирование только личного слоя: OpenEditorAt возвращает nil для base/project (тест). Регистрация: поле activeLogicEditor, страница logic-editor, mode.logic-editor, screen-binding''и logic.save (Ctrl+S) и logic.copy (c) для подсказок и справки; Close списка убирает и редактор. Локализация: 6 новых ключей (action.logic_save, action.logic_copy, tui.logic_editor_footer, tui.logic_saved, tui.logic_copied, mode.logic-editor) через localetl для 9 локалей, validate OK (753 ключа). Тесты logic_test.go: открытие личного файла с контентом и mode, сохранение правки на диск, отказ редактора для base/project, защита от затирания внешней правки, копия из просмотра → файл на диске, редактор с копией, конфликт повторной копии. Документация: docs/keyboard-controls.md. Записи GIF не перезаписывались: новый экран ни в одном tape не показывается, подсказки main-экрана не изменились (screen-binding''и видны только на своих страницах). Проверки: gofmt, go vet ./..., go build ., go test ./..., go test -race ./..., coverage 84.2% (мин. 60), localetl validate — все пройдены. Разблокированы: родитель TSK-01MAVE0VDNVZ6F961Q8NNYK5S2 (каркас редактора) и TSK-01MAVE0VSJ1ZRF64HJWN56Y21N (подсветка и редактирование с dirty state).'
created_at: 2026-12-27T11:48:27.34144475Z
updated_at: 2026-12-27T12:07:20.991571175Z
completed_at: 2026-12-27T12:07:20.991571175Z
reopened_at: null
deleted_at: null
---

TUI-экран редактора личного слоя на базе просмотрщика: из экрана списка исходников и просмотра файл личного слоя открывается в редакторе (textarea, правка, сохранение по Ctrl+S через сервисный write-API SUB-01MAVN8QMDYKJ5G8ANJPPSRN7G), файлы base/project открываются read-only с действием «скопировать в личный слой» как стартовой точкой. Редактирование только личного слоя. Строки через localetl, регистрация в справке, тесты tcell.SimulationScreen (открытие, правка, сохранение, копирование, отказ записи base). Часть задачи TSK-01MAVE0VDNVZ6F961Q8NNYK5S2.
