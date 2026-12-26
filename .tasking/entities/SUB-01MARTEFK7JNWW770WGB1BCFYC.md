---
schema: 1
id: SUB-01MARTEFK7JNWW770WGB1BCFYC
kind: subtask
title: Исправить stale currentItem в списке документов (documents.go)
priority: 30
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: 'Сделано в коммите 18d8105: documents.go — SetChangedFunc/SetSelectedFunc передают индекс колбэка в previewAt(index)/OpenAt(index); клавиатурный путь сохранён через OpenSelected(). Покрыто тестом TestDocumentsMouseClickOpensClickedRow (клик по второй строке открывает второй документ; падает на коде до исправления; race-clean).'
created_at: 2026-12-26T09:20:57.447104704Z
updated_at: 2026-12-26T09:42:32.242729482Z
completed_at: 2026-12-26T09:42:32.242729482Z
reopened_at: null
deleted_at: null
---

internal/tui/documents.go:45 — SetSelectedFunc игнорирует индекс и OpenSelected читает List.GetCurrentItem(): mouse-клик по непервому документу открывает первый. Исправить передачей индекса из колбэка, добавить SimulationScreen mouse-тест (клик по второй строке открывает второй документ).

<!-- tasking-decompose:fingerprint=44a66885a6b5365c0a94a385802aeb7ba073cf45f7f4f01c33c6c98cb3d3f3de:index=0 -->
