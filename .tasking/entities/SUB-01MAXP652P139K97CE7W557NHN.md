---
schema: 1
id: SUB-01MAXP652P139K97CE7W557NHN
kind: subtask
title: Восстанавливать буферы и курсоры при запуске TUI
priority: 30
parent: TSK-01MAVE690V4NGEG4H6XFSAV7A9
depends_on:
    - SUB-01MAXP652P139K97CE7SMVC9G6
result: 'LogicSourcesScreen восстанавливает Session.LogicBuffers один раз на App через sync.Once: порядок, active buffer, dirty local content и cursor/scroll. Чистые буферы перечитываются; dirty сохраняют SavedContent digest как expected version, внешние изменения помечаются externalReload и при Save открывают существующий конфликт. rememberSession обновляет Session под sessionMu и использует текущий debounce/flush; глобальные key handling, Save/SaveAll, close и pendingCursor draw фиксируют актуальные позиции. loadBuffer больше не заменяет expected version внешней версией при переключении dirty buffer. SimulationScreen-тест реального service reopen проверяет dirty content, active editor, исходный cursor, built-in buffer, XDG state и отказ перезаписи external. go test/race/vet/build прошли, покрытие 84,6%. Коммит f495d45.'
created_at: 2026-12-28T06:42:42.390005215Z
updated_at: 2026-12-28T07:10:05.392208082Z
completed_at: 2026-12-28T07:10:05.392208082Z
reopened_at: null
deleted_at: null
---

Загружать сохранённые buffers в LogicSourcesScreen, восстанавливать dirty/local content и позиции без записи в .tasking; добавить debounce/flush интеграцию и SimulationScreen/race-тесты перезапуска, выполнить стандартные проверки и покрытие.

<!-- tasking-decompose:fingerprint=c39697cca6f13f2a4ddaeb6c7879a8b489848b86900ffd90d141dfa77754dbd7:index=1 -->
