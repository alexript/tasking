---
schema: 1
id: EPI-01MAY4P9VQF78NPVF5JDMGP8RD
kind: epic
title: Внедрение редактора gomacs как внутреннего пакета
priority: 4000
created_at: 2026-12-28T10:56:11.639982744Z
updated_at: 2026-12-31T07:10:30.755857601Z
completed_at: 2026-12-31T07:10:30.755857601Z
reopened_at: null
deleted_at: null
---

Цель: заменить самописный экран редактирования бизнес-логики (tview.TextArea + самописная подсветка) на emacs-подобный редактор на базе кода https://github.com/japanoise/gomacs  (MIT, ~6.7K строк без bindata), вендоренного в репозиторий как внутренний пакет (upstream мёртв с 2024-04, единственный носитель кода — этот проект). Ключевые работы: импорт снапшота с лицензионным нотисом; перенос терминального слоя termbox→tcell v2 (~19 прямых вызовов SetCell/Clear/Flush/PollEvent в render.go, input.go, syntax.go, window.go); перевод трёх блокирующих циклов PollEvent в асинхронную машину состояний под tview InputCapture; интеграция с существующей механикой logic-редактора (буферы, табы, outline, goto-definition, session restore, сохранение с конфликт-резолюцией storage.Version); zygomys v5→v9 для lisp.go. Ограничения: не тащить bindata.go и syntax_files (подсветка уже есть на chroma), вырезать dired/shell/suspend, сохранить копирайт-нотис MIT (© chameleon 2017–2022, ixtenu 2022, nsf 2012).
