---
schema: 1
id: TSK-01MA4RM3V7T4GFJVWN6GWHFZHC
kind: task
title: Хранение и обратный индекс related_to
priority: 100
parent: STO-01MA4RJTS3MTK7MBNKYRBBKZN6
result: 'Добавлено хранение related_to (коммит 46d0bec). Решение по schema: версия остаётся 1, поле опциональное (related_to,omitempty); старые файлы читаются без изменений, для запущенных старых процессов введена capability entity.related_to в handshake (CompatibilityError с required_capabilities; null related_to санитизируется по существующему механизму). MarshalEntity сортирует и дедуплицирует ID (детерминированно); каноническое хранение пары один раз обеспечивает доменный LinkRelated (сторона меньшего ID), чтение толерантно к обратному размещению, дубли пары на обеих сторонах отклоняется. Строгий parser (validateRelatedTo) отклоняет malformed ID (domain.IDKind), self-ссылки и дубликаты в списке. ValidateEntities добавила issues: missing_relation (unknown), invalid_relation (неверный kind держателя или связанного), duplicate_relation (пара сохранена более одного раза). Обратный индекс: query.Index получил Relations (симметричный idSet, обе стороны из rebuild) c accessor Related(id), обновляется в Apply/Remove без рассинхрона с Rebuild (проверено assertMatchesRebuild). Тесты: storage/relations_test.go (round-trip, strict parse, legacy, capability handshake, ValidateEntities, LoadProject), query/relations_test.go (оба направления, Apply/Remove). gofmt, go test ./..., -race (storage/query/service), vet, build, coverage 83.8% — проходят.'
created_at: 2026-12-18T14:24:16.23171333Z
updated_at: 2026-12-21T10:19:09.00530026Z
completed_at: 2026-12-21T10:19:09.00530026Z
reopened_at: null
deleted_at: null
---

Добавить опциональное `related_to` в Markdown front matter с явным решением schema version/миграции и чтением старых файлов. Хранить каждую пару один раз в каноническом порядке ID, обратные ссылки вычислять и восстанавливать из rebuildable index; сериализация сортирует и дедуплицирует ID, строгий parser отклоняет malformed/self/unknown/duplicate связи.
