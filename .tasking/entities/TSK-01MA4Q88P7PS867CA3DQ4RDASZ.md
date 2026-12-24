---
schema: 1
id: TSK-01MA4Q88P7PS867CA3DQ4RDASZ
kind: task
title: Сценарий основных фильтров поиска
priority: 620
parent: STO-01MA4Q5MNW86XXBD92KH62YM47
result: 'Добавлен `.tasking/ux/scenarios/search-entity-filters.yaml` (version 1): 8 entities со всеми kind, состояниями open/ready/blocked/done, зависимостями и пограничными priority 0/5/10/20. Цель покрывает последовательные и совместные kind/state/parent/min/max filters, проверку каждого результата и Preview, копирование parent ID из snapshot и reset в empty/any. 16 criteria проверяют доступность Filters, каждый kind/state, parent Preview, включительные границы priority, combined filters, reset и сохранение entity count. Smoke `UXS-01MAMS563CH335YH1FEBD4WEGN` успешно загрузил fixture и все criteria; корректный finish сохранил `RPT-01MAMS563CH335YH1FEBD4WEGN` без действий. Тесты UX ресурсов на обоих размерах и tasking_validate проходят. Код: commit 9659a95 Add search filter UX scenario.'
created_at: 2026-12-18T14:00:19.399790769Z
updated_at: 2026-12-24T19:42:20.1751589Z
completed_at: 2026-12-24T19:42:20.1751589Z
reopened_at: null
deleted_at: null
---

Добавить `search-entity-filters`: последовательно и совместно применить kind, state, parent ID, min/max priority; проверить каждый результат и сброс фильтров. Fixture должен содержать все kind и состояния open/ready/blocked/done с пограничными приоритетами.
