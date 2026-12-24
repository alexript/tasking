---
schema: 1
id: TSK-01MA4Q9R848BVESNX2VD21NM8T
kind: task
title: Сценарий подтверждения мягкого удаления
priority: 620
parent: STO-01MA4Q5MWPES3EE0C3JPZC621G
result: 'Добавлен `.tasking/ux/scenarios/delete-confirm-cancel.yaml` (version 1): ветвь Delete task → Delete child и Neighbor task. Цель покрывает Delete confirmation, Cancel и Esc без изменений, мягкое удаление всей ветви, выбор соседней сущности и Details, корзину без физического удаления, повторное действие над удалённой ветвью и restore через Enter/r со стабильным TSK- ID и исходным parent. 10 criteria проверяют modal, отмены, выбор Neighbor, обе записи в trash, повторное удаление, restore и entity_count=5. Smoke `UXS-01MAMSR07ZXGS0TCJQPNDJA3GR` успешно загрузил fixture и criteria; корректный finish сохранил `RPT-01MAMSR07ZXGS0TCJQPNDJA3GR` без действий. Тесты UX ресурсов на обоих размерах и tasking_validate проходят. Код: commit 0a4db17 Add soft deletion UX scenario.'
created_at: 2026-12-18T14:01:08.1007339Z
updated_at: 2026-12-24T19:52:40.6531137Z
completed_at: 2026-12-24T19:52:40.6531137Z
reopened_at: null
deleted_at: null
---

Добавить `delete-confirm-cancel`: Delete открывает подтверждение; Cancel/Esc оставляет сущность активной, подтверждение скрывает её из дерева и переводит в корзину без физического удаления. Проверить выбор соседней сущности, Details и повторное удаление уже удалённой ветви.
