---
schema: 1
id: TSK-01MA4RM3ZCC2WQPC3PBTZV8RF3
kind: task
title: Service LinkRelated, Related и UnlinkRelated
priority: 200
parent: STO-01MA4RJTS3MTK7MBNKYRBBKZN6
result: 'Реализованы service-операции related_to (коммит 48a5cba). Service.LinkRelatedWithVersion/LinkRelated, UnlinkRelatedWithVersion/UnlinkRelated и read-only Related в internal/service/relations.go: проходят через общий mutate с project lock, reloadForWrite, expected_version (ErrVersionConflict при stale), атомарной записью через persistChangedEntities (diff находит держателя пары даже если Link вызван с другой стороны) и детерминированными событиями watcher (ChangeSet operation link_related/unlink_related с шаблоном сообщения в DefaultTemplate). Link существующей пары в любом направлении возвращает created=false без записи; Unlink отсутствующей — removed=false; Related читает оба направления. Rename/move сохраняют связи (проверено), delete/restore не порождают дубликатов: после restore повторный Link возвращает created=false, связи читаются и в удалённом состоянии. Тесты service/relations_test.go: round-trip через переоткрытие проекта, version conflict (stale digest), валидация (self/epic/unknown/deleted), unlink, lifecycle. gofmt, go test ./..., -race (service, mcpserver), vet, build, coverage 84.8% по затронутым пакетам — проходят.'
created_at: 2026-12-18T14:24:16.364801355Z
updated_at: 2026-12-21T10:22:25.070896368Z
completed_at: 2026-12-21T10:22:25.070896368Z
reopened_at: null
deleted_at: null
---

Реализовать операции общего application service с expected_version, project lock, атомарной записью и детерминированными событиями watcher. Link возвращает created=false для существующей пары, Unlink — removed=false для отсутствующей; Related читает оба направления. Переименование/move сохраняет ID и связи, delete/restore не порождает дубликатов.
