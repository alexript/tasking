---
schema: 1
id: SUB-01MAVG6B2W9SV6F0KJYJ0RE1E5
kind: subtask
title: TUI-экран списка исходников по слоям с навигацией
priority: 20
parent: TSK-01MAVE0ST5TTZSTPDFATADZHHK
depends_on:
    - SUB-01MAVG5YCPPMV676RB4MP229HP
created_at: 2026-12-27T10:19:28.220143134Z
updated_at: 2026-12-27T10:19:45.691496189Z
completed_at: null
reopened_at: null
deleted_at: null
---

Экран TUI со списком исходников бизнеслогики, сгруппированным по слоям base/personal/project (данные через сервисный API SUB-01MAVG5YCPPMV676RB4MP229HP). Навигация клавиатурой (j/k/стрелки, Enter для открытия выбранного файла в просмотре, Esc назад) и мышью. Обновление через tview UI event loop, адаптивность 120×40 и 80×24. Строки интерфейса через localetl (en-US и ru-RU), регистрация экрана в приложении и справке по горячим клавишам. Тесты через tcell.SimulationScreen: видны все три слоя, навигация, открытие файла, адаптивность. Часть задачи TSK-01MAVE0ST5TTZSTPDFATADZHHK.
