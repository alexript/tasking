---
schema: 1
id: TSK-01MA4Q88RVRFAZYK3BPC98GFKH
kind: task
title: Сценарий группировки и сортировки
priority: 630
parent: STO-01MA4Q5MNW86XXBD92KH62YM47
result: 'Добавлен `.tasking/ux/scenarios/search-group-sort.yaml` (version 1): 6 entities с разными parents/kinds/states, priority ties, deterministic created/updated timestamps и dependency count 0/1/2. Цель покрывает Group none/parent/kind/state/priority, Sort relevance/priority/title/ID/created/updated/dependency count в обоих направлениях, стабильные tie-breakers, лимит и правильный Preview после смены порядка. 15 criteria проверяют группировки, каждый вид сортировки, Preview, limit, повторяемость и сохранение entities. Актуальный StartUXDriver в тестах проектных ресурсов загружает fixture на 120x40 и 80x24; tasking_validate valid=true. Код: commit a076cfd Add search grouping and sorting UX scenario.'
created_at: 2026-12-18T14:00:19.483924874Z
updated_at: 2026-12-24T20:11:14.5336946Z
completed_at: 2026-12-24T20:11:14.5336946Z
reopened_at: null
deleted_at: null
---

Добавить `search-group-sort`: Group none/parent/kind/state/priority и Sort relevance/priority/title/ID/created/updated/dependency count в обоих направлениях. Проверить заголовки групп, стабильные tie-breakers, лимит результатов и сохранение корректного Preview при смене порядка.
