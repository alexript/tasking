---
schema: 1
id: TSK-01MA4Q94XQ1RY9NM4A70F2XHP0
kind: task
title: Сценарий blocked → ready → done
priority: 620
parent: STO-01MA4Q5MSAED2VSSC8QDD33X6T
result: 'Добавлен `.tasking/ux/scenarios/dependency-readiness.yaml` (version 1): Dependent task blocked двумя зависимостями разных kind — Subtask dependency и Bug dependency. Цель покрывает отказ x с entity_blocked без смены состояния, частичное завершение с сохранением blocked, ввод обязательных Result через UI, ready после обеих зависимостей, done и reopen Dependent task с сохранением связей/ID и reopen timestamp. 10 criteria проверяют обе зависимости, ошибку, partial blocked, сохранённые Result, ready/done/reopen и entity_count=6. Smoke `UXS-01MAMSM7QKEEVF0PE7K1ZHP2V5` успешно загрузил fixture и criteria; корректный finish сохранил `RPT-01MAMSM7QKEEVF0PE7K1ZHP2V5` без действий. Тесты UX ресурсов на обоих размерах и tasking_validate проходят. Код: commit 1facd1d Add dependency readiness UX scenario.'
created_at: 2026-12-18T14:00:48.311632685Z
updated_at: 2026-12-24T19:50:40.476717Z
completed_at: 2026-12-24T19:50:40.476717Z
reopened_at: null
deleted_at: null
---

Добавить `dependency-readiness`: задача зависит от двух работ разных kind; пока они активны видны blocked и отказ завершения `entity_blocked`. После частичного завершения блокировка остаётся, после полного появляется ready, затем зависимая задача завершается и корректно переоткрывается.
