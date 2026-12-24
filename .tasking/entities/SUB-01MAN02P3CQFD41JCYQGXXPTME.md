---
schema: 1
id: SUB-01MAN02P3CQFD41JCYQGXXPTME
kind: subtask
title: Добавить agent-project-selection
priority: 700
parent: TSK-01MA4QC5BGVY2TEF222ZF6RBB3
depends_on:
    - SUB-01MAN02P3CDCHT33N9RAD4G193
result: 'Добавлен `.tasking/ux/scenarios/agent-project-selection.yaml` (version 1): fixture configuration сначала содержит solo, затем через Settings добавляются zeta/alpha. Цель покрывает немедленный P, startup spinner, project-only контекст при выбранной entity, fake prompt/response, Esc с close, name-sorted selection, отмену и запуск alpha. 9 criteria проверяют solo, project responses, Esc, список alpha/zeta, отмену, выбор alpha и сохранение 3 entities. Используется in-process fixture из commit 5d543aa. Актуальный StartUXDriver и Agent tests проходят на обоих размерах; tasking_validate valid=true. Код: commit a96a635 Add project agent selection UX scenario.'
created_at: 2026-12-24T21:42:24.6204454Z
updated_at: 2026-12-24T21:52:21.4113595Z
completed_at: 2026-12-24T21:52:21.4113595Z
reopened_at: null
deleted_at: null
---

Создать сценарий с одним и несколькими test agents: немедленный P, name-sorted выбор, spinner, project-only контекст, отмена выбора и Esc с завершением fake session.

<!-- tasking-decompose:fingerprint=8d2b035be98b5dabb28fcdeff67e5b3a2c02eea56e41fca8514105f9e1c31b2c:index=1 -->
