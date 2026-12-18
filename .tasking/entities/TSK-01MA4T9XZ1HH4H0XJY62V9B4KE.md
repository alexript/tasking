---
schema: 1
id: TSK-01MA4T9XZ1HH4H0XJY62V9B4KE
kind: task
title: Интеграционная матрица временных Git-репозиториев
priority: 0
parent: STO-01MA4T5DD5ZAPN7D1TF2X29DHP
created_at: 2026-12-18T14:53:39.681191259Z
updated_at: 2026-12-18T15:18:29.188437636Z
completed_at: null
deleted_at: null
---

Создать tests на реальном go-git без сетевых remote: initial/unborn и обычная ветка, detached HEAD, вложенный project root, `.git` file/linked worktree и no-git no-op. Для каждого сценария проверять commit/tree/message/parents, сохранение staged/unstaged/untracked пользовательских файлов и точный набор resource paths, включая batch и ignored-path policy.
