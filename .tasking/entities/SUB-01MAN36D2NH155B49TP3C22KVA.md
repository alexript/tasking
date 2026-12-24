---
schema: 1
id: SUB-01MAN36D2NH155B49TP3C22KVA
kind: subtask
title: Добавить session-state-restart
priority: 700
parent: TSK-01MA4QD6YHQJ971DGE8ANHTEX1
depends_on:
    - SUB-01MAN36D2NNKF53DGK6KZD6X3G
result: 'Добавлен `.tasking/ux/scenarios/session-state-restart.yaml` (version 1): Nested task/child, collapse/expand и `[`/`]` перед управляемым restart. Цель проверяет восстановление stable selection, branches и proportions из XDG state, отсутствие session files в репозитории, controlled deletion прежнего ID и valid fallback. 8 criteria покрывают selection/branch/layout restoration, fallback, focus и исходный entity_count=4. Используется restart harness из commit c84121f. StartUXDriver и restart tests проходят на обоих размерах; tasking_validate valid=true. Код: commit 948661a Add session restoration UX scenario.'
created_at: 2026-12-24T22:36:52.1811804Z
updated_at: 2026-12-24T22:48:32.4609531Z
completed_at: 2026-12-24T22:48:32.4609531Z
reopened_at: null
deleted_at: null
---

Создать сценарий выбора вложенной сущности, collapse/expand и tree proportions, управляемый restart, проверку XDG restoration, отсутствие state в репозитории и fallback при удалении прежнего ID.

<!-- tasking-decompose:fingerprint=d11c754531b10881400c44802f9a5d639aa50661e7b93249146ea7170d6d49e4:index=1 -->
