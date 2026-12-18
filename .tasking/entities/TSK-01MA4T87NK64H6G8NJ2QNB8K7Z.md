---
schema: 1
id: TSK-01MA4T87NK64H6G8NJ2QNB8K7Z
kind: task
title: Пользовательские шаблоны и preview
priority: 0
parent: STO-01MA4T5D7H8GXQX7X1J42B6XYP
created_at: 2026-12-18T14:52:44.083078935Z
updated_at: 2026-12-18T15:18:28.43423058Z
completed_at: null
deleted_at: null
---

Реализовать безопасные Go templates с typed context Operation/Kind/ID/Title/Paths/Count/ChangeSummary и per-operation overrides. Проверять синтаксис, неизвестные поля, пустой результат и слишком длинный subject до сохранения; preview показывает пример для выбранной операции и источник активного шаблона, ошибка не прерывает resource write и попадает в pending diagnostics.
