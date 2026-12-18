---
schema: 1
id: TSK-01MA4VABWCQQDT1Z5D6SXD663C
kind: task
title: Service CRUD и восстановление планов
priority: 200
parent: STO-01MA4V96ZNABX9YFH0SMV2EN3K
created_at: 2026-12-18T15:11:22.508308068Z
updated_at: 2026-12-18T15:20:30.55819642Z
completed_at: null
deleted_at: null
---

Реализовать Create/List/Get/Update/Delete/Restore через общий service с expected_version и сохранением case IDs при полном обновлении списка. List фильтрует entity_id/include_deleted и сортирует created_at/ID, Delete только устанавливает deleted_at, Restore сохраняет историю; watcher публикует отдельные regression events без изменения entity readiness/completion.
