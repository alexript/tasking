---
schema: 1
id: TSK-01MA4SS7D7C89KEG5ZKBNKSN4G
kind: task
title: Транзакционный service DecomposeTask
priority: 400
parent: STO-01MA4RJTS3MTK7MBNKYRBBKZN6
created_at: 2026-12-18T14:44:32.295298832Z
updated_at: 2026-12-18T15:19:08.57739961Z
completed_at: null
deleted_at: null
---

Реализовать атомарное создание подзадач через общий application service: допустим только активный неудалённый parent kind task, непустые уникальные titles, default_priority.subtask или явные priority, dependencies только на элементы плана/допустимые сущности с cycle detection. Повтор плана сопоставляет точные существующие дети и возвращает no-op, неоднозначные совпадения — conflicts; project lock, staged writes и rollback исключают частичную декомпозицию, watcher события публикуются после commit.
