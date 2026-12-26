---
schema: 1
id: BUG-01MAS79CWGFP2W27C962814YZ8
kind: bug
title: 'Группы: клавиатурный выбор заголовка группы не делает group.rename доступным (нужен клик мышью)'
priority: 40
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
created_at: 2026-12-26T13:05:22.320747794Z
updated_at: 2026-12-26T13:05:22.320747794Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Проблема

В UX-сессии grouping-newcomer (сессия UXS-01MAS6XRVHN3EXCVVJNWBE906K, отчёт RPT-01MAS6XRVHN3EXCVVJNWBE906K, finding FND-000001, evidence screen-step-000026-after) выявлено: после клавиатурной навигации Up с epic-узла на заголовок группы (Research) детали показывают сводку группы (ID GRP-…), но действие group.rename остаётся недоступным (binding enabled=false), и клавиша R не открывает форму переименования. Клик мышью по той же строке группы сразу делает group.rename доступным.

## Влияние

Пользователь клавиатуры не может переименовать группу после навигации стрелками: панель деталей показывает группу, действие недоступно, требуется мышь. Несогласованность между узлом, чьи детали показаны, и Tree.GetCurrentNode(), по которому вычисляется Available.

## Направление исправления

Синхронизировать Tree.GetCurrentNode() с узлом, выбранным стрелками, либо вычислять Available group.rename/group.assign по узлу, чьи детали показаны. Добавить SimulationScreen-тест: после Up на group-узел ActionGroupRename доступен.
