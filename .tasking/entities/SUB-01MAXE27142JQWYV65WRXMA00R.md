---
schema: 1
id: SUB-01MAXE27142JQWYV65WRXMA00R
kind: subtask
title: Локализовать и документировать историю навигации
priority: 20
parent: TSK-01MAVE674J8TDCNMZXD9EYKA33
depends_on:
    - SUB-01MAXE27142JQWYV65WP6KQX4Q
result: 'Документированы Alt+Left/Alt+Right и лимит 32 мест в docs/business-logic.md и keyboard-controls.md, включая сохранение cursor/scroll, query reference и diagnostics filter. Подписи action.logic_back/forward добавлены во все 9 локалей через localetl, validate: 830 ключей. logic.tape демонстрирует Back/Forward поддерживаемым VHS Ctrl+Alt+Left/Right и использует ./tasking; fixture переведён на //, поэтому diagnostics содержит только намеренный broken.lisp. logic.gif (45,08 с) записан и покадрово проверен, включая viewer→reference→viewer→reference и остальные экраны. go test/race/vet/build прошли, покрытие 84,6%. Коммит 7559569.'
created_at: 2026-12-28T04:20:44.708595391Z
updated_at: 2026-12-28T05:23:21.319889304Z
completed_at: 2026-12-28T05:23:21.319889304Z
reopened_at: null
deleted_at: null
---

Добавить подписи действий через localetl во все локали, обновить docs/business-logic.md и затронутый logic.tape/GIF, проверить кадры и выполнить стандартные проверки и покрытие.

<!-- tasking-decompose:fingerprint=33a29ae8ff3ef184d348e7ac3df283a9f3714e42c1ae8ed8b537aea53a5fb8a5:index=2 -->
