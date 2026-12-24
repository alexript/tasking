---
schema: 1
id: TSK-01MA4QAGBT6XZ915E8NN20EM08
kind: task
title: Сценарий ошибок и восстановления диагностики
priority: 700
parent: STO-01MA4Q5N0KHTZHPJ2H5GPNNJ63
created_at: 2026-12-18T14:01:32.794523502Z
updated_at: 2026-12-24T21:40:16.0176741Z
completed_at: 2026-12-24T21:40:16.0176741Z
reopened_at: null
deleted_at: null
---

Добавить `diagnostics-invalid-recovery`: управляемый fixture/harness создаёт malformed Markdown, неверный parent/dependency, duplicate ID и cycle по отдельным вариантам. Проверить конкретные ошибки и сохранность экрана, затем управляемое исправление и `r` с переходом к валидному состоянию без прямых записей исследователя в TUI.
