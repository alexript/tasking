---
schema: 1
id: SUB-01MAMW9D0SB6SH63BMGQJT7ASQ
kind: subtask
title: Проверить Save user/project и Reset
priority: 630
parent: TSK-01MA4QB9HABJSSX9NB63SFRAFF
depends_on:
    - SUB-01MAMW9D0SVE19YCH4H27KAZZB
result: '`change-theme` обновлён до version 4: Apply session для всех themes, попытка Save user с видимой ошибкой защиты реальной user config, Save Mocha в project, выбор theme в Reset project и восстановление inherited value. Цель явно проверяет отсутствие записи session/user config, границы isolated fixture и стабильные entity ID/config keys. Добавлены 6 criteria: user scope, write protection, reset key/button/result и main tree после reset; всего 21. Актуальный StartUXDriver загружает сценарий на обоих размерах; связанные Settings/UXApp тесты и tasking_validate проходят. Код: commit 8041c8a Cover theme save scopes and reset UX.'
created_at: 2026-12-24T20:36:10.3939336Z
updated_at: 2026-12-24T20:52:23.9812385Z
completed_at: 2026-12-24T20:52:23.9812385Z
reopened_at: null
deleted_at: null
---

Расширить change-theme: Apply session, Save user/project и Reset project override. Проверить границы fixture, отсутствие записи session state и сохранение стабильных ID/config keys.

<!-- tasking-decompose:fingerprint=773a08c8a2538a8049ef12bae1ff9d1ba129333e17f95c66b08a826681d0bdb6:index=2 -->
