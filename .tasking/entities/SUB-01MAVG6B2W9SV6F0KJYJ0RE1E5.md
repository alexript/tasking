---
schema: 1
id: SUB-01MAVG6B2W9SV6F0KJYJ0RE1E5
kind: subtask
title: TUI-экран списка исходников по слоям с навигацией
priority: 20
parent: TSK-01MAVE0ST5TTZSTPDFATADZHHK
depends_on:
    - SUB-01MAVG5YCPPMV676RB4MP229HP
result: 'TUI-экран списка исходников реализован (коммит 2d2255a). Код (internal/tui/logic.go): глобальное действие ActionLogic (logic.sources) на клавише l открывает страницу "logic" — список tview.List, сгруппированный по слоям Built-in/Personal/Project с числом файлов в заголовке раздела; пустые слои видны как "(0)". Данные — Service.LogicSources() (SUB-…95HP), Refresh() перечитывает через UI event loop. Enter открывает выбранный файл на read-only странице "logic-file" (TextView без переноса, заголовок «слой · имя», Esc назад к списку, Esc из списка — на главный экран). Заголовки-слои не выбираются: обёртка logicList корректирует выделение на файловую строку перед Draw (tview присваивает индекс после changed-колбэка, поэтому правка внутри колбэка затирается — решение задокументировано комментарием); работает и для клика мышью. Регистрация в приложении (app.go, поля activeLogicSources/activeLogicFile), иконка, screen-binding logic.close (Esc) для подсказок и справки; mode.logic/mode.logic-file для заголовка окна. Локализация: 8 новых ключей (action.logic, tui.logic_sources, tui.logic_layer_{builtin,personal,project}, tui.logic_source_title, mode.logic, mode.logic-file) через localetl для всех 9 локалей, validate OK (747 ключей в каждой). Тесты logic_test.go через tcell.SimulationScreen: все три слоя и файлы видны при 120×40 и 80×24, пустые слои видимы, выделение соскальзывает с заголовков (вперёд и назад), read-only просмотр содержит исходник и заголовок «слой · имя», mode-переходы logic-file → logic → main. Документация: docs/keyboard-controls.md (клавиша l). По правилу Interface demo GIF перезаписаны все шесть записей (demo, navigation, entity-lifecycle, settings, regression-plans, ux-resources) vhs v2 с актуального бинаря; demo.gif проверен визуально. Проверки: gofmt, go vet ./..., go build ., go test ./..., go test -race ./..., coverage 84.2% (мин. 60), localetl validate — все пройдены. Следствия: экран просмотра без подсветки — база для TSK-01MAVE0TP8F (подсветка отдельной задачей); footer основного экрана теперь содержит подсказку l (в condensed-режиме может быть за многоточием) — UX baselines основного экрана требуют перезаписи после перезапуска MCP-сервера (сервер stale относительно HEAD, tasking_ux_save_baseline откажется без allow_stale_server=true); это входит в задачу TSK-01MAVE65KH3F40Q1J2FK1YFN34 (UX baselines экранов логики).'
created_at: 2026-12-27T10:19:28.220143134Z
updated_at: 2026-12-27T11:46:53.289968366Z
completed_at: 2026-12-27T11:46:53.289968366Z
reopened_at: null
deleted_at: null
---

Экран TUI со списком исходников бизнеслогики, сгруппированным по слоям base/personal/project (данные через сервисный API SUB-01MAVG5YCPPMV676RB4MP229HP). Навигация клавиатурой (j/k/стрелки, Enter для открытия выбранного файла в просмотре, Esc назад) и мышью. Обновление через tview UI event loop, адаптивность 120×40 и 80×24. Строки интерфейса через localetl (en-US и ru-RU), регистрация экрана в приложении и справке по горячим клавишам. Тесты через tcell.SimulationScreen: видны все три слоя, навигация, открытие файла, адаптивность. Часть задачи TSK-01MAVE0ST5TTZSTPDFATADZHHK.
