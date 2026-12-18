---
schema: 1
id: TSK-01MA4VB7091JYY7TST125XBAQY
kind: task
title: MCP update/delete/restore регрессионных планов
priority: 400
parent: STO-01MA4V976QJJR6WB2RQRY8VDEZ
created_at: 2026-12-18T15:11:50.281991345Z
updated_at: 2026-12-18T15:20:30.895905644Z
completed_at: null
deleted_at: null
---

Добавить typed `tasking_regression_plan_update`, `tasking_regression_plan_delete` и `tasking_regression_plan_restore` с id/expected_version. Update принимает metadata и полный ordered cases с сохранением IDs, Delete/Restore идемпотентны и возвращают changed=false при повторе; version conflict и invalid cases отклоняют всю запись, run history остаётся неизменной.
