---
schema: 1
id: SUB-01MAMXRAF2HAENCSRR1GBNQ1Z0
kind: subtask
title: Проверить Reset project и session isolation
priority: 640
parent: TSK-01MA4QB9Q2EK4HZ60SSYWH5EN5
depends_on:
    - SUB-01MAMXRAF2NPENVFXDVTHQMTK9
result: '`settings-sources-defaults` обновлён до version 3: Save project внутри fixture и Reset project для search.limit, search.sort и default_priority. Критерии проверяют выбор reset keys и наследование user values limit=7, sort=title, task=10, subtask=4, успешный Reset, отсутствие session persistence и сохранение entity IDs/data. Добавлены 8 criteria, всего 26. Актуальный StartUXDriver загружает fixture на обоих размерах; Settings/UXApp тесты и tasking_validate проходят. Код: commit d5c5b93 Cover configuration reset inheritance UX.'
created_at: 2026-12-24T21:01:47.8748027Z
updated_at: 2026-12-24T21:17:11.2953881Z
completed_at: 2026-12-24T21:17:11.2953881Z
reopened_at: null
deleted_at: null
---

Расширить settings-sources-defaults: наследование после Reset project, отсутствие записи session changes и ограничение изменений isolated fixture.

<!-- tasking-decompose:fingerprint=ec0bae75d817d73da6b4324f5b7ce00cd14a0a953b0bbdf5facc6cfcb776c1c7:index=2 -->
