---
schema: 1
id: TSK-01MARP0K05AQ02VE2DBS27HDNM
kind: task
title: tasking_decompose_task отклоняет декомпозицию багов (kind=bug)
priority: 20
parent: STO-01MAP2PKZFNPBYYS74VSK9Q2MV
created_at: 2026-12-26T08:03:27.877637187Z
updated_at: 2026-12-26T08:03:27.877637187Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Что происходило

При попытке декомпозировать трудоёмкий баг BUG-01MAPJ912BP5M7QQ4JWB09T27S («UX evaluator: критерии со снятым evidence помечаются failed») через tasking_decompose_task инструмент отклонил операцию: «decomposition planning applies only to tasks and subtasks, got kind bug».

## Влияние

AGENTS.md обязывает декомпозировать трудоёмкие задачи на субтаски перед выполнением, но багы (которые тоже бывают трудоёмкими, как этот: три независимых исправления + обновление baseline) декомпозировать нельзя — агент вынужден либо выполнять многошаговый баг монолитно без отслеживания прогресса в tasking, либо обходить правило вручную.

## Предложение

Разрешить tasking_decompose_task для kind=bug (создавать под ним субтаски наравне с task) либо задокументировать в AGENTS.md, что баги декомпозиции не подлежат.
