---
schema: 1
id: SUB-01MAPWNZ9NEPXAH8Q1CE4Q923B
kind: subtask
title: 'Тесты SimulationScreen: визуальная различимость полей и фокус'
priority: 20
parent: TSK-01MAPR05HCX0CKBRJKKQJGDSSQ
depends_on:
    - SUB-01MAPWNQV16M108VSXCGDK8MVW
created_at: 2026-12-25T15:21:31.189351892Z
updated_at: 2026-12-25T15:21:44.06999429Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Что сделать

Добавить/обновить тесты на tcell.SimulationScreen (120×40 и 80×24) для диалогов с формами:

- Поля визуально различимы между собой (подсветка строки сфокусированного поля/стили подписей из родительской задачи SUB-01MAPWNQV16M108VSXCGDK8MVW).
- Tab/Backtab переключают фокус, подсветка следует за фокусом.
- Вид согласован между диалогами (settings, entity-form и др.).

## Проверки

go test ./... зелёный; тесты проходят под -race.

## Критерий готовности

Тесты фиксируют визуальную различимость полей и поведение фокуса; зависит от SUB-01MAPWNQV16M108VSXCGDK8MVW.
