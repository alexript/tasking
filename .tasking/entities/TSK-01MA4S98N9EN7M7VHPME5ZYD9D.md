---
schema: 1
id: TSK-01MA4S98N9EN7M7VHPME5ZYD9D
kind: task
title: MCP tasking_adjust_priorities
priority: 400
parent: STO-01MA4S6KBND5RG3QB4NA572A9Y
created_at: 2026-12-18T14:35:49.28921388Z
updated_at: 2026-12-18T15:20:01.555249313Z
completed_at: null
deleted_at: null
---

Зарегистрировать typed tool со списком changes или recommendation IDs и `dry_run` по умолчанию true. Output разделяет preview/applied, per-entity before/after, no-ops, ranking impact, versions и conflicts; `dry_run:false` требует явного подтверждения вызывающей стороны и применяет batch атомарно. Любой stale version/invalid item отклоняет всю операцию без частичных записей.
