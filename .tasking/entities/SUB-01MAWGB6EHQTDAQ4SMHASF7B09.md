---
schema: 1
id: SUB-01MAWGB6EHQTDAQ4SMHASF7B09
kind: subtask
title: Undo/redo для буферов редактора
priority: 20
parent: TSK-01MAVE67ZTFPP6HK6GZYV6P18V
result: 'Реализованы Ctrl+Z undo и Ctrl+Y redo с независимой историей содержимого и строки курсора для каждого logicBuffer. Переключение буферов сохраняет историю; новая правка после undo обрезает redo-ветку. Dirty state вычисляется относительно последнего сохранённого содержимого, поэтому undo/redo к сохранённой версии корректно снимает маркер. Добавлен сквозной тест переключения personal/project буферов, сохранения, undo/redo и новой ветки правок; обновлена docs/keyboard-controls.md. Коммит 90a3668 (`feat(tui): preserve undo history per logic buffer`). Полные go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84.6%.'
created_at: 2026-12-27T19:41:21.745575769Z
updated_at: 2026-12-27T20:12:14.341330736Z
completed_at: 2026-12-27T20:12:14.341330736Z
reopened_at: null
deleted_at: null
---

Реализовать отмену и повтор правок в буфере редактора исходников с предсказуемой историей, горячими клавишами и тестами.

<!-- tasking-decompose:fingerprint=413287b2b17f5104d124f5518342806780edf284fbc4ead5cf1c2886ee5f63c7:index=0 -->
