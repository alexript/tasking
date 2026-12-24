---
schema: 1
id: SUB-01MAMXRAF2NPENVFXDVTHQMTK9
kind: subtask
title: Покрыть search и default priority настройки
priority: 640
parent: TSK-01MA4QB9Q2EK4HZ60SSYWH5EN5
depends_on:
    - SUB-01MAMXRAF2E7GWVD9XTFJ45JND
result: '`settings-sources-defaults` обновлён до version 2: search group=kind (user), sort=priority и limit=12 (project), default priorities epic=1/story=2/task=30/subtask=15/bug=5. Цель проверяет создание каждого kind с configured default и ошибки invalid limit/group/sort/default priority с сохранением предыдущих значений и формы. Добавлены 12 criteria, всего 18. Актуальный StartUXDriver загружает fixture на обоих размерах; связанные CreateForm/Settings тесты и tasking_validate проходят. Код: commit 7da39b2 Cover search and default priority settings UX.'
created_at: 2026-12-24T21:01:47.8748027Z
updated_at: 2026-12-24T21:15:07.600103Z
completed_at: 2026-12-24T21:15:07.600103Z
reopened_at: null
deleted_at: null
---

Расширить settings-sources-defaults: search group/sort/limit, default priority для каждого kind и видимые ошибки недопустимых значений без порчи конфигурации.

<!-- tasking-decompose:fingerprint=ec0bae75d817d73da6b4324f5b7ce00cd14a0a953b0bbdf5facc6cfcb776c1c7:index=1 -->
