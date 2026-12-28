---
schema: 1
id: SUB-01MAXM5WZMY7AAWQ76HE5GZ80J
kind: subtask
title: Реализовать сохранение всех dirty-буферов одним действием
priority: 40
parent: TSK-01MAVE68DM3QEHT4K0WABFGM1D
result: Добавлен Save All по Ctrl+Shift+S на sources/viewer/editor. SaveAll сташит активный buffer, сохраняет только dirty через Service.SaveLogicSource с per-buffer expected version, обновляет versions/savedContent/dirty, один раз вызывает reload; чистые пропускаются, no-dirty reload не выполняется. При ResourceConflict открывает существующий reload/overwrite/cancel для нужного файла, прочие правки остаются dirty; прочие ошибки не перезаписываются. Добавлены action.logic_save_all, tui.logic_saved_all/no_dirty во все 9 локалей (835 ключей, validate). SimulationScreen-тест сохраняет два dirty, оставляет clean, проверяет один reload и no-dirty вызов. docs и logic.tape обновлены; GIF 48,44 с проверен. go test/race/vet/build прошли, покрытие 84,6%. Коммит 03eb818.
created_at: 2026-12-28T06:07:36.948829265Z
updated_at: 2026-12-28T06:35:05.703565391Z
completed_at: 2026-12-28T06:35:05.703565391Z
reopened_at: null
deleted_at: null
---

Добавить Save All в LogicSourcesScreen: текущий и остальные dirty buffers сохраняются через общий service с expected versions, чистые пропускаются, reload применяется один раз; добавить локализованную команду и SimulationScreen-тесты.

<!-- tasking-decompose:fingerprint=7f8b5f29b254c84a61d754b7219eeefa3a3b9e7e58d3e627c65d11e23cd8bcb1:index=0 -->
