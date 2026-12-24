---
schema: 1
id: TSK-01MA4Q9503VZABCQWHK15TEME4
kind: task
title: Сценарий ранжирования готовой работы
priority: 630
parent: STO-01MA4Q5MSAED2VSSC8QDD33X6T
result: 'Добавлен `.tasking/ux/scenarios/ready-work-ranking.yaml` (version 1): 9 entities с High priority bug, Direct blocker/dependent, Transitive blocker и двухуровневой цепочкой, Older equal-priority task и deterministic timestamps. Цель покрывает r, ranking по priority/transitive/direct unblock impact/created_at/stable ID, Up/Down и click с обновлением details/explanation, Enter в нужную ветвь и повторные запуски без изменения порядка или данных. 10 criteria проверяют экран, p100, оба unblock impact, created tie, keyboard/mouse details, Enter, повторяемость и entity_count=9. Актуальный StartUXDriver загружает fixture на 120x40 и 80x24; tasking_validate valid=true. Код: commit 21dd965 Add ready work ranking UX scenario.'
created_at: 2026-12-18T14:00:48.387442954Z
updated_at: 2026-12-24T20:16:00.3037587Z
completed_at: 2026-12-24T20:16:00.3037587Z
reopened_at: null
deleted_at: null
---

Добавить `ready-work-ranking`: список `r` ранжируется по priority, transitive/direct unblock impact, created_at и ID; Up/Down и click обновляют детали и объяснение, Enter открывает кандидата в дереве. Проверить повторный запуск без изменения порядка и данных.
