---
schema: 1
id: SUB-01MAN3WPMKJHAFA1WSDD5YN8QT
kind: subtask
title: Проверить readiness и PickWork при related_to
priority: 800
parent: TSK-01MA4RPG4WHV7RSNXW2RGB55XT
depends_on:
    - SUB-01MAN3WPMK82M9DTEY94B85ZCC
result: 'Добавлен `TestServiceRelatedLinksDoNotAffectReadinessOrPickWork`: повторные Link/Unlink не меняют depends_on, blocked state, ReadyWork ordering или PickWork. После Complete зависимости проверяются неизменный completed_at и выбор разблокированной задачи; после Reopen восстанавливаются blocked/ready и прежний PickWork. Все focused и полные go test ./..., vet/build проходят. Race недоступен на windows/arm64. Код: commit ef00157 Test relation neutrality for work selection.'
created_at: 2026-12-24T22:49:02.8678583Z
updated_at: 2026-12-24T23:07:34.1716221Z
completed_at: 2026-12-24T23:07:34.1716221Z
reopened_at: null
deleted_at: null
---

Проверить неизменность depends_on, ready/blocked/done, completion и PickWork при любых Link/Unlink операциях.

<!-- tasking-decompose:fingerprint=752a3979e8dfee2ef998c190ee8eb7b9bd7bbfb464c1931b5ab8196de7ff72aa:index=2 -->
