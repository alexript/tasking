---
schema: 1
id: SUB-01MAXJMGEXW2MRC60MJA4BYR07
kind: subtask
title: Ограничить число открытых буферов логики
priority: 40
parent: TSK-01MAVE67ZTFPP6HK6GZYV6P18V
result: 'Введён лимит 16 открытых source buffers в LogicSourcesScreen для viewer/editor/search/diff. При переполнении вытесняется первый чистый буфер (предпочтительно неактивный) со статусом; dirty buffers сохраняются. Если все 16 dirty, новый файл отклоняется без изменения набора с понятной ошибкой; повторное открытие существующего разрешено. Добавлены tui.logic_buffer_evicted/limit во все 9 локалей через localetl, validate: 832 ключа. SimulationScreen-тест подтверждает вытеснение built-in, сохранение dirty content, отказ и сообщения; docs/business-logic.md обновлён. go test/race/vet/build прошли, покрытие 84,6%. Коммит e3f36d7.'
created_at: 2026-12-28T05:40:38.493474238Z
updated_at: 2026-12-28T05:55:02.312935635Z
completed_at: 2026-12-28T05:55:02.312935635Z
reopened_at: null
deleted_at: null
---

Задать разумный лимит открытых буферов, применять его в LogicSourcesScreen при открытии файлов без потери существующих dirty buffers; добавить понятную локализованную диагностику и SimulationScreen-тесты.

<!-- tasking-decompose:fingerprint=84d6d232d8ea3994254910f05e9600c18f2e9aea13063371e4d5cf166f667790:index=0 -->
