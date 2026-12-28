---
schema: 1
id: SUB-01MAXP652P139K97CE7W557NHN
kind: subtask
title: Восстанавливать буферы и курсоры при запуске TUI
priority: 30
parent: TSK-01MAVE690V4NGEG4H6XFSAV7A9
depends_on:
    - SUB-01MAXP652P139K97CE7SMVC9G6
created_at: 2026-12-28T06:42:42.390005215Z
updated_at: 2026-12-28T06:42:42.390005215Z
completed_at: null
reopened_at: null
deleted_at: null
---

Загружать сохранённые buffers в LogicSourcesScreen, восстанавливать dirty/local content и позиции без записи в .tasking; добавить debounce/flush интеграцию и SimulationScreen/race-тесты перезапуска, выполнить стандартные проверки и покрытие.

<!-- tasking-decompose:fingerprint=c39697cca6f13f2a4ddaeb6c7879a8b489848b86900ffd90d141dfa77754dbd7:index=1 -->
