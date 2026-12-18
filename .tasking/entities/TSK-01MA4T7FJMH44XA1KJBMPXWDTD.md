---
schema: 1
id: TSK-01MA4T7FJMH44XA1KJBMPXWDTD
kind: task
title: Index-safe формирование коммита go-git
priority: 0
parent: STO-01MA4T5D5RK04NT5KRHFPA82QJ
created_at: 2026-12-18T14:52:19.412698216Z
updated_at: 2026-12-18T15:18:28.129595821Z
completed_at: null
deleted_at: null
---

Реализовать коммит через изолированный index или low-level objects: взять HEAD tree, наложить только ChangeSet paths/bytes/modes, создать tree/commit и обновить ref без изменения пользовательского index/worktree. Проверять итоговый tree и отсутствие staged чужих путей; удалённые файлы допускаются только из явного ChangeSet, untracked/modified вне списка не затрагиваются.
