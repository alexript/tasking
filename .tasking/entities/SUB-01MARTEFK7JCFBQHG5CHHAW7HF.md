---
schema: 1
id: SUB-01MARTEFK7JCFBQHG5CHHAW7HF
kind: subtask
title: Исправить stale currentItem в persona form (goals list)
priority: 25
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: 'Сделано в коммите 18d8105: persona_form.go — SetSelectedFunc goals-списка вызывает loadGoalAt(index); loadSelectedGoal() сохранён как обёртка GetCurrentItem() для клавиатуры. Паттерн идентичен documents/trash, покрытым race-clean mouse-тестами.'
created_at: 2026-12-26T09:20:57.447104704Z
updated_at: 2026-12-26T09:42:43.456666558Z
completed_at: 2026-12-26T09:42:43.456666558Z
reopened_at: null
deleted_at: null
---

internal/tui/persona_form.go:131 (goals list) — проверить и исправить аналогично + тест.

<!-- tasking-decompose:fingerprint=44a66885a6b5365c0a94a385802aeb7ba073cf45f7f4f01c33c6c98cb3d3f3de:index=3 -->
