---
schema: 1
id: TSK-01MA4RNSA1M14D26PMWJCCY7F2
kind: task
title: MCP tasking_link_related
priority: 400
parent: STO-01MA4RJV4GEN2V74FHGMGBVMJB
related_to:
    - TSK-01MA4RNSBTY9Z97JW460RMXXF5
created_at: 2026-12-18T14:25:10.977851068Z
updated_at: 2026-12-21T14:46:48.194028428Z
completed_at: null
reopened_at: null
deleted_at: null
---

Добавить typed mutation tool с `id`, `related_id` и optional expected_version. Output возвращает canonical pair, created=true/false, updated entity/version и обе стороны связи; вызов A→B и B→A идемпотентен. Self-link, deleted, unknown, wrong kind и version conflict маппируются в существующие структурированные коды без частичной записи.
