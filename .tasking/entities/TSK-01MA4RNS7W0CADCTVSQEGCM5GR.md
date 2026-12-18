---
schema: 1
id: TSK-01MA4RNS7W0CADCTVSQEGCM5GR
kind: task
title: MCP tasking_related
priority: 300
parent: STO-01MA4RJV4GEN2V74FHGMGBVMJB
created_at: 2026-12-18T14:25:10.908035348Z
updated_at: 2026-12-18T15:19:35.995081379Z
completed_at: null
deleted_at: null
---

Добавить typed read tool по `id` с relations независимо от направления хранения, canonical pair IDs и entity summaries, отсортированные детерминированно. Возвращать deleted state связанного элемента без подмены его данных; отсутствие связей — пустой список, unsupported kind/unknown ID — единая ошибка схемы.
