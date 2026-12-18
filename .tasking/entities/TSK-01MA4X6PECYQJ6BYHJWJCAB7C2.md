---
schema: 1
id: TSK-01MA4X6PECYQJ6BYHJWJCAB7C2
kind: task
title: Service управления группами и назначениями
priority: 200
parent: STO-01MA4X5AYB5T9ZC8C81MM5MP0X
created_at: 2026-12-18T15:44:19.404100436Z
updated_at: 2026-12-18T15:44:19.404100436Z
completed_at: null
deleted_at: null
---

Добавить Create/Rename/Delete/RestoreGroup и AssignEpic/UnassignEpic/MoveEpic с expected state version. Delete скрывает группу и логически переводит её эпики в ungrouped, не меняя entity files; Restore возвращает группу по явным правилам без неожиданного переназначения. Все операции идемпотентны, детерминированы и публикуют отдельные user-state events.
