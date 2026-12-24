---
schema: 1
id: TSK-01MA4Q7GKPBSCBDV996EWWH691
kind: task
title: Сценарий навигации по дереву и связям
priority: 610
parent: STO-01MA4Q5MJ7KSK88DR509FQZV55
result: 'Добавлен `.tasking/ux/scenarios/tree-navigation.yaml` (version 1): развёрнутая иерархия из 6 entities и связь Child subtask depends_on Dependency task. Цель покрывает Up/Down, u/n, expand/collapse, Space и mouse click, синхронизацию selected ID/Details/Depends on/Blocks, границы первой/последней строки и повторное раскрытие ветви. 12 observable criteria проверяют focus, выбор subtask/dependency/parent/child, Depends on и Blocks, re-expanded Child bug, границы, сохранение entity count и доступность Details. Smoke `UXS-01MAMREVDMW2HQJG9G60VGA5MC`: все сущности и критерии загружены, корректный finish сохранил `RPT-01MAMREVDMW2HQJG9G60VGA5MC` без действий (goal_achieved=false намеренно). Тесты проектных UX ресурсов на 120x40 и 80x24 и `tasking_validate` проходят. Код: commit 524d61c Add tree navigation UX scenario.'
created_at: 2026-12-18T13:59:54.742057539Z
updated_at: 2026-12-24T19:30:11.7083405Z
completed_at: 2026-12-24T19:30:11.7083405Z
reopened_at: null
deleted_at: null
---

Добавить `tree-navigation`: на развёрнутом fixture проверить Up/Down, `u`, `n`, `+`, `-`, Space и click по ветви; при каждом выборе синхронно меняются selected ID, Details и Depends on/Blocks. Отдельно проверить границы списка и повторное раскрытие ветви.
