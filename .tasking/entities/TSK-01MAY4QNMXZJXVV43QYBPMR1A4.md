---
schema: 1
id: TSK-01MAY4QNMXZJXVV43QYBPMR1A4
kind: task
title: Решение по Lisp-слою gomacs (v9 или вырезание)
priority: 4000
parent: STO-01MAY4PN3GEYZCN7Q87DQ7M2VZ
depends_on:
    - TSK-01MAY4Q511M23YNDD593WQP7E8
created_at: 2026-12-28T10:56:56.477088361Z
updated_at: 2026-12-28T10:57:16.230474674Z
completed_at: null
reopened_at: null
deleted_at: null
---

Принять решение по lisp.go gomacs (803 строки): мигрировать на glycerine/zygomys/v9 v9.6.4, проверив API-совместимость (в gomacs он на v5.1.2+incompatible), либо осознанно вырезать Lisp-скриптинг редактора — он не связан с бизнес-логикой tasking; решение и причины записать в результат задачи; выбранный вариант должен пройти race/vet.
