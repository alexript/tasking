---
schema: 1
id: SUB-01MARTEFK7VAF9PSZCW8Q8HM1W
kind: subtask
title: Исправить stale currentItem в trash и group-restore
priority: 30
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: 'Сделано в коммите 18d8105: lifecycle.go (trash) и group_lifecycle.go — RestoreAt(index) из SetSelectedFunc, RestoreSelected() сохранён для клавиатуры (''r''). Покрыто тестом TestTrashMouseClickRestoresClickedRow (клик по второй строке восстанавливает вторую сущность; падает на коде до исправления; race-clean).'
created_at: 2026-12-26T09:20:57.447104704Z
updated_at: 2026-12-26T09:42:32.586168416Z
completed_at: 2026-12-26T09:42:32.586168416Z
reopened_at: null
deleted_at: null
---

internal/tui/lifecycle.go:136 (trash RestoreSelected) и internal/tui/group_lifecycle.go:68 (RestoreSelected) — оба читают GetCurrentItem вместо индекса колбэка: клик по строке восстанавливает не ту сущность. Исправить + mouse-тесты на оба экрана.

<!-- tasking-decompose:fingerprint=44a66885a6b5365c0a94a385802aeb7ba073cf45f7f4f01c33c6c98cb3d3f3de:index=1 -->
