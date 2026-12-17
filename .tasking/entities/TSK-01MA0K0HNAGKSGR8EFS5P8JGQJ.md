---
schema: 1
id: TSK-01MA0K0HNAGKSGR8EFS5P8JGQJ
kind: task
title: Проверять соответствие имени файла и ID сущности
priority: 30
parent: STO-01MA0JRGQVQNH48FJ1YBSAMB46
created_at: 2026-12-16T23:29:14.4102692Z
updated_at: 2026-12-17T09:13:42.691053587Z
completed_at: 2026-12-17T09:13:42.691053587Z
deleted_at: null
---

internal/storage/project.go:52-75 загружает сущность по ID из YAML: файл X.md с id: Y становится сущностью Y без issue; запись пойдёт в Y.md (markdown.go:145-147), а X.md останется и вечно попадает в загрузку и watcher. Добавить проверку соответствия имени файла и ID при загрузке (issue invalid_filename или duplicate), тест на расхождение.
