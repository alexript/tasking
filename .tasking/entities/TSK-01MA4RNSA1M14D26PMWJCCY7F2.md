---
schema: 1
id: TSK-01MA4RNSA1M14D26PMWJCCY7F2
kind: task
title: MCP tasking_link_related
priority: 400
parent: STO-01MA4RJV4GEN2V74FHGMGBVMJB
created_at: 2026-12-18T14:25:10.977851068Z
updated_at: 2026-12-18T15:19:36.116681265Z
completed_at: null
deleted_at: null
---

Добавить typed mutation tool с `id`, `related_id` и optional expected_version. Output возвращает canonical pair, created=true/false, updated entity/version и обе стороны связи; вызов A→B и B→A идемпотентен. Self-link, deleted, unknown, wrong kind и version conflict маппируются в существующие структурированные коды без частичной записи.
