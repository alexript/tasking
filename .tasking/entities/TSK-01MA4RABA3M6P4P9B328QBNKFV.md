---
schema: 1
id: TSK-01MA4RABA3M6P4P9B328QBNKFV
kind: task
title: Версии и совместимость scenario
priority: 200
parent: STO-01MA4R6G8CF3NTA1KFR6D51WTA
created_at: 2026-12-18T14:18:56.195750649Z
updated_at: 2026-12-18T15:21:42.953881713Z
completed_at: null
deleted_at: null
---

При изменении несовместимых fixture/criteria требовать повышение version и показывать затронутые baselines/replay history. Реализовать явную миграцию копии с diff, чтение поддерживаемых старых версий и отказ неизвестных полей/версий без перезаписи; существующие `create-first-task`, `find-and-edit-task`, `change-theme` сохранить воспроизводимыми.
