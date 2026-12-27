---
schema: 1
id: TSK-01MAVE2VHF7SJTMBT1YBKN3C7H
kind: task
title: Безопасное поведение при ошибках перезагрузки
priority: 20
parent: STO-01MARJ6G9TBZZAPYH8RBYGHFZE
depends_on:
    - TSK-01MAVE2V6DV4TQSHN3GJ8X1Q0E
created_at: 2026-12-27T09:42:36.847780924Z
updated_at: 2026-12-27T09:46:00.941399836Z
completed_at: null
reopened_at: null
deleted_at: null
---

При ошибке перезагрузки продолжает действовать предыдущий согласованный набор исходников; ошибки видны в диагностике, повторная попытка возможна без перезапуска. Race-тесты конкурентных перезагрузок. Часть истории STO-01MARJ6G9TBZZAPYH8RBYGHFZE.
