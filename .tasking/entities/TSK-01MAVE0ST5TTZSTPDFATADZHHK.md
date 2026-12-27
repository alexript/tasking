---
schema: 1
id: TSK-01MAVE0ST5TTZSTPDFATADZHHK
kind: task
title: Экран списка исходников логики по слоям с навигацией
priority: 10
parent: STO-01MAPSTYCTTXVT8NHC5VM19Z0E
result: 'Экран списка исходников логики по слоям выполнен через две подзадачи: SUB-01MAVG5YCPPMV676RB4MP229HP (сервисный API Service.LogicSources, коммит 1b7295d) и SUB-01MAVG6B2W9SV6F0KJYJ0RE1E5 (TUI-экран, коммит 2d2255a). Итог: клавиша l открывает экран со списком исходников, сгруппированным по слоям Built-in/Personal/Project (пустые слои видимы с числом файлов 0), навигация клавиатурой и мышью с невыбираемыми заголовками слоёв, Enter открывает выбранный файл в read-only просмотре (база без подсветки для задачи TSK-01MAVE0TP8F5M7J5M370F9E9QF), Esc — навигация назад/закрытие. Данные детерминированы (сервисный API, слои base→personal→project, файлы по имени), обновление через tview UI event loop (Refresh), адаптивность 120×40 и 80×24 покрыта тестами tcell.SimulationScreen, строки интерфейса локализованы через localetl для 9 локалей, подсказка зарегистрирована в справке. Проверки: gofmt, vet, build, test, race, coverage 84.2%, localetl validate — пройдены; шесть interface-записей GIF перезаписаны. UX baselines основного экрана (изменился footer hints) — в задаче TSK-01MAVE65KH3F40Q1J2FK1YFN34 после перезапуска MCP-сервера.'
created_at: 2026-12-27T09:41:29.541246936Z
updated_at: 2026-12-27T11:47:20.029001727Z
completed_at: 2026-12-27T11:46:53.290015867Z
reopened_at: null
deleted_at: null
---

Экран со списком исходников бизнеслогики, сгруппированным по слоям base/personal/project. Навигация клавиатурой и мышью, открытие выбранного файла в просмотре. Обновление через tview UI event loop, адаптивность 120×40 и 80×24. Часть истории STO-01MAPSTYCTTXVT8NHC5VM19Z0E.
