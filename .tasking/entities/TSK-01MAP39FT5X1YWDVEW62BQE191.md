---
schema: 1
id: TSK-01MAP39FT5X1YWDVEW62BQE191
kind: task
title: Tape UX-ресурсов для документации
priority: 50
parent: STO-01MAP372EFYN7X1JCNWK30K96K
result: 'Сделано в коммите 7012b61. Создан docs/images/ux-resources.tape (vhs v2.0.1): изолированный проект с theme catppuccin-macchiato, persona newcomer и сценарием change-theme; видимый поток — U открывает браузер UX-ресурсов, fuzzy-поиск «theme» → форма сценария → Ctrl+P чистый Markdown-предпросмотр (goal/fixture/criteria без YAML), возврат, сброс фильтра, поиск «newcomer» → форма персоны → Ctrl+P предпросмотр, Esc до main, q. Записан docs/images/ux-resources.gif (22.28 с, 708 КБ, PlaybackSpeed 2); кадры проверены через ffmpeg: браузер с поиском, оба предпросмотра, возврат на main. GIF встроен в docs/features.md (bullet про UX-исследователя + подпись). Фрагмент из demo.tape выносить не потребовалось — текущий demo.tape уже не содержит блока UX-ресурсов. Временные файлы записи удалены; свежий бинарник для записи собран в ~/bin/tasking.'
created_at: 2026-12-25T07:57:47.71765047Z
updated_at: 2026-12-26T18:38:40.288671993Z
completed_at: 2026-12-26T18:38:40.288671993Z
reopened_at: null
deleted_at: null
---

## Что сделать

Создать docs/images/ux-resources.tape: браузер UX-ресурсов (U), поиск ресурса, предпросмотр persona/scenario без YAML-шума (Ctrl+P). Вынести соответствующий фрагмент второго запуска текущего demo.tape. Сгенерировать docs/images/ux-resources.gif.

Размещение: встроить в docs/features.md (раздел про UX-исследователя); если к моменту выполнения появится отдельная глава про UX-исследования — в неё.

## Проверки

vhs ux-resources.tape проигрывается без сбоев; gif встроен в документацию; действия соответствуют текущему resource browser.
