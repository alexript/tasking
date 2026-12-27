---
schema: 1
id: TSK-01MAVE761CP8J078Z74TW73ZST
kind: task
title: Валидация и защита от внешних правок
priority: 30
parent: STO-01MARJC9CZNN10W20SC3XXQN35
depends_on:
    - TSK-01MAVE75GNXQD2WH9VGZFW7KE2
created_at: 2026-12-27T09:44:58.668359613Z
updated_at: 2026-12-27T09:46:36.776090087Z
completed_at: null
reopened_at: null
deleted_at: null
---

Валидация перед сохранением парсером интерпретатора и проверка контрактов hook-точек; поведение при ошибке сохранения совпадает с личным слоем (зафиксированное решение). Защита от затирания внешних правок: если файл изменился на диске после открытия, сохранение требует явного подтверждения перечитки. Часть истории STO-01MARJC9CZNN10W20SC3XXQN35.
