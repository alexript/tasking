---
schema: 1
id: TSK-01MA4VABWCQQDT1Z5D6SXD663C
kind: task
title: Service CRUD и восстановление планов
priority: 200
parent: STO-01MA4V96ZNABX9YFH0SMV2EN3K
result: 'Реализованы service Create/List/Get/Update/Delete/Restore для regression plans с RLC-ID, сохранением полного порядка cases, expected_version, no-op обработкой и идемпотентным changed=false. Delete мягкий, Restore сохраняет историю; List фильтрует entity/include_deleted и сортирует created_at/ID. Watcher публикует typed RegressionPlan/RegressionRun events, Service обновляет regression indexes без изменения entity state; добавлены реальные watcher и CRUD/external тесты. Обновлён PLAN. Коммит: 703897f. go test ./..., go vet ./..., go build . и coverage 83.2% проходят; race недоступен на windows/arm64.'
created_at: 2026-12-18T15:11:22.508308068Z
updated_at: 2026-12-22T01:51:11.224794Z
completed_at: 2026-12-22T01:51:11.224794Z
reopened_at: null
deleted_at: null
---

Реализовать Create/List/Get/Update/Delete/Restore через общий service с expected_version и сохранением case IDs при полном обновлении списка. List фильтрует entity_id/include_deleted и сортирует created_at/ID, Delete только устанавливает deleted_at, Restore сохраняет историю; watcher публикует отдельные regression events без изменения entity readiness/completion.
