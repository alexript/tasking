---
schema: 1
id: SUB-01MB08SB2B6Q9TVHQQXPTDKWG7
kind: subtask
title: Инкрементальные доменные индексы состояний и зависимостей в query
priority: 20
parent: TSK-01MAZZMPXN3XWVZF9K950MYBQT
depends_on:
    - SUB-01MB08SB2B6Q9TVHQQXNND59CN
created_at: 2026-12-29T06:46:14.347439301Z
updated_at: 2026-12-29T06:46:18.815565122Z
completed_at: null
reopened_at: null
deleted_at: null
---

Добавить в query.Index инкрементальный кэш производных состояний (done/blocked/open/ready/hidden) по образцу существующих StateIDs/rebuildStates/Apply: пересчёт только затронутых сущностей и поддеревьев при Apply/Remove/ApplyExternal вместо полного обхода графа на каждый запрос; сервисный доступ к состоянию сущности без вычисления с нуля. Реверс-граф зависимостей для замены domain.Blocks в горячем пути. Тесты эквивалентности прямому вычислению domain.EntityState/IsDone/Blocks: циклы зависимостей, удалённые, reopen, внешние изменения через ApplyExternal.

<!-- tasking-decompose:fingerprint=2726cf403095c1166332bbb9c9a7d1cfd0c8c731ec6d3f116741a94fc5d79152:index=1 -->
