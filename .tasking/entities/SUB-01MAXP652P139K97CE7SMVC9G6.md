---
schema: 1
id: SUB-01MAXP652P139K97CE7SMVC9G6
kind: subtask
title: Сохранять набор буферов логики в XDG state
priority: 40
parent: TSK-01MAVE690V4NGEG4H6XFSAV7A9
result: 'Session расширена LogicBufferState и ActiveLogicBuffer: layer/name, local Content, SavedContent, Dirty, ScrollRow, CursorLine и порядок открытия. YAML сохраняет структуру детерминированно, поля omitempty обратно совместимы со старыми сессиями. Round-trip тест проверяет Unicode/контент, dirty/cursor/scroll, активный ключ и байт-идентичность повторного Save; файл создаётся только в XDG_STATE_HOME и project directory не создаётся. go test/race/vet/build прошли, покрытие 84,6%. Коммит e9cd96b.'
created_at: 2026-12-28T06:42:42.390005215Z
updated_at: 2026-12-28T06:53:04.579832281Z
completed_at: 2026-12-28T06:53:04.579832281Z
reopened_at: null
deleted_at: null
---

Расширить пользовательское состояние: layer/name, saved/local content, dirty, cursor/scroll и активный буфер; детерминированная сериализация, обратная совместимость, запись вне проектного каталога и unit-тесты state.

<!-- tasking-decompose:fingerprint=c39697cca6f13f2a4ddaeb6c7879a8b489848b86900ffd90d141dfa77754dbd7:index=0 -->
