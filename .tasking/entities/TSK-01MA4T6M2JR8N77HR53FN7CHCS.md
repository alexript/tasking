---
schema: 1
id: TSK-01MA4T6M2JR8N77HR53FN7CHCS
kind: task
title: Обнаружение worktree и политика путей
priority: 0
parent: STO-01MA4T5D458B7N52ZSZKFSDT3A
created_at: 2026-12-18T14:51:51.250503752Z
updated_at: 2026-12-18T15:18:27.875916226Z
completed_at: null
deleted_at: null
---

Реализовать discovery от project root вверх для `.git` directory/file, вложенного проекта, submodule и linked worktree; bare repository и отсутствие Git обрабатывать явно. Все resource paths переводить в slash-relative пути worktree с запретом `..`, absolute и symlink escape; игнорируемые файлы не включать незаметно, а возвращать понятный skipped/conflict статус.
