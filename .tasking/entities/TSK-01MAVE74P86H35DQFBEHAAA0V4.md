---
schema: 1
id: TSK-01MAVE74P86H35DQFBEHAAA0V4
kind: task
title: Валидация операций с файлами, диагностика и тесты
priority: 40
parent: STO-01MARJC923QWT7GRB8PH9NSWC6
depends_on:
    - TSK-01MAVE74AK0TZ1QD5043FKRC7G
created_at: 2026-12-27T09:44:57.288208684Z
updated_at: 2026-12-27T09:46:36.072656132Z
completed_at: null
reopened_at: null
deleted_at: null
---

Валидация операций: конфликты имён файлов и определений внутри слоя отклоняются с объяснением; после операций слои перечитываются, ошибки видны в диагностике. Все операции через общий application service; проектные файлы остаются пригодными для версионирования в Git (стабильное содержимое и порядок). Обновление docs; тесты через tcell.SimulationScreen; стандартные проверки проходят. Критерий готовности истории STO-01MARJC923QWT7GRB8PH9NSWC6.
