---
schema: 1
id: TSK-01MA4QD6YHQJ971DGE8ANHTEX1
kind: task
title: Сценарий восстановления session state
priority: 700
parent: STO-01MA4Q5NBH88AG2A5Y5TV1EF0V
created_at: 2026-12-18T14:03:01.457211026Z
updated_at: 2026-12-24T22:48:32.4609531Z
completed_at: 2026-12-24T22:48:32.4609531Z
reopened_at: null
deleted_at: null
---

Добавить `session-state-restart`: выбрать вложенную сущность, свернуть/развернуть ветви и изменить ширину дерева, затем выполнить управляемый restart harness с тем же project state. Проверить восстановление selection, branches и proportions из XDG state, отсутствие записи session state в репозиторий и корректный fallback при отсутствии прежнего ID.
