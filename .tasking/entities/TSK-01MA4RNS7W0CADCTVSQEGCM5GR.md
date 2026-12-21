---
schema: 1
id: TSK-01MA4RNS7W0CADCTVSQEGCM5GR
kind: task
title: MCP tasking_related
priority: 300
parent: STO-01MA4RJV4GEN2V74FHGMGBVMJB
related_to:
    - TSK-01MA4RNSA1M14D26PMWJCCY7F2
created_at: 2026-12-18T14:25:10.908035348Z
updated_at: 2026-12-21T14:46:48.097134414Z
completed_at: null
reopened_at: null
deleted_at: null
---

Добавить typed read tool по `id` с relations независимо от направления хранения, canonical pair IDs и entity summaries, отсортированные детерминированно. Возвращать deleted state связанного элемента без подмены его данных; отсутствие связей — пустой список, unsupported kind/unknown ID — единая ошибка схемы.
