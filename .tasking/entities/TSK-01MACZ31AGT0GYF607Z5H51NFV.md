---
schema: 1
id: TSK-01MACZ31AGT0GYF607Z5H51NFV
kind: task
title: Исправить клавиатурную навигацию и взаимодействие с фильтрами на панели поиска
priority: 70
parent: STO-01MAC8ZM7Q2WY1S7EC3V37NZ1K
created_at: 2026-12-21T18:51:12.0800644Z
updated_at: 2026-12-21T23:29:55.0778788Z
completed_at: 2026-12-21T23:29:55.0778788Z
reopened_at: null
deleted_at: null
---

На экране поиска можно набрать запрос, но клавиатурная навигация по результатам недоступна и с фильтрами нельзя взаимодействовать. У строки запроса не задан SetDoneFunc: InputField поглощает Tab/Enter/Esc как «finished» с nil-callback (tview v0.42.0 inputfield.go:616), а tview не выполняет автоматический Tab-циклинг фокуса между примитивами (application.go:439-446) — фокус навсегда остаётся в Query, таблица Results (SetSelectable, search.go:104-108) и форма фильтров Controls недостижимы с клавиатуры. Существующие тесты дергают SetText/SetCurrentOption напрямую (internal/tui/search_test.go:73-108), минуя реальную доставку событий. Требуется: реализовать явную навигацию фокуса (Tab/Shift-Tab/стрелки: Query → фильтры → Results → Preview), проверить работу dropdown-фильтров с клавиатуры и мышью, добавить регрессионный тест с реальной доставкой событий (InjectKey через Application) и проверить в живом терминале.
