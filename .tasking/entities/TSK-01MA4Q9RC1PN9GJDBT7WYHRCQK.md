---
schema: 1
id: TSK-01MA4Q9RC1PN9GJDBT7WYHRCQK
kind: task
title: Сценарий корзины и восстановления ветви
priority: 620
parent: STO-01MA4Q5MWPES3EE0C3JPZC621G
result: 'Добавлен `.tasking/ux/scenarios/trash-restore.yaml` (version 1): Deleted parent и Independent child имеют собственные deleted_at, Inherited child скрыт только наследованием. Цель покрывает t, Up/Down и различение записей по тексту/стабильным ID, restore предка через Enter только с несамостоятельно удалённым потомком, отдельный restore через r, исходный parent и TSK- ID, пустую корзину и Esc с фокусом в дереве. 11 criteria проверяют записи, навигацию, restore обоих уровней, inherited/independent поведение, empty trash, focus и entity_count=4. Smoke `UXS-01MAMSX6RH7AEFXJ7CZ758EMTB` успешно загрузил fixture и criteria; корректный finish сохранил `RPT-01MAMSX6RH7AEFXJ7CZ758EMTB` без действий. Тесты UX ресурсов на обоих размерах и tasking_validate проходят. Код: commit 00ed5ba Add trash restoration UX scenario.'
created_at: 2026-12-18T14:01:08.22534299Z
updated_at: 2026-12-24T19:55:29.6493133Z
completed_at: 2026-12-24T19:55:29.6493133Z
reopened_at: null
deleted_at: null
---

Добавить `trash-restore`: fixture с независимо удалёнными потомком и предком; список `t`, Up/Down и Details различают записи, Enter и `r` восстанавливают выбранную сущность. При восстановлении предка возвращаются только не удалённые самостоятельно потомки; проверить пустую корзину и Esc.
