---
schema: 1
id: TSK-01MA0K0VSAS82JJNZH6E0Y47M5
kind: task
title: Сохранять права файла при атомарной перезаписи
priority: 30
parent: STO-01MA0JRGQVQNH48FJ1YBSAMB46
created_at: 2026-12-16T23:29:24.778357Z
updated_at: 2026-12-17T09:16:19.953997056Z
completed_at: 2026-12-17T09:16:19.953997056Z
deleted_at: null
---

internal/storage/atomic.go:61-67: временный файл Chmod(0o644) + rename заменяют существующий файл с иными правами (например, пользовательским 0600) — исходный режим не сохраняется. Сохранять режим существующего файла (os.Stat) или настраиваемый; тест на сохранение прав.
