---
schema: 1
id: TSK-01MA4RNSBTY9Z97JW460RMXXF5
kind: task
title: MCP tasking_unlink_related
priority: 400
parent: STO-01MA4RJV4GEN2V74FHGMGBVMJB
result: |-
    Реализован typed mutation tool tasking_unlink_related (коммит fd5edf1).

    ## Что сделано
    - internal/mcpserver/link_tools.go: UnlinkRelatedInput {id, related_id, expected_version (version сущности id)} → UnlinkRelatedOutput {removed, pair {holder, other}, source (свежий EntityView с версией), relations (актуальный список RelatedEntity источника после операции, построенный тем же кодом, что tasking_related)}. Удаление через service.UnlinkRelatedWithVersion (mutate unlink_related, project lock, expected_version → version_conflict). Повторный unlink в любом направлении — безопасный no-op (removed=false, записи нет; domain.UnlinkRelated чистит обе стороны при наличии пары). Self-link явно отклоняется invalid_argument (domain.ErrInvalidRelation) — домен сам не проверяет self для unlink, проверка добавлена в обработчике. Unknown → not_found (entity_id через WithEntityID). Markdown не меняется при ошибках (mutate атомарен); удаляется только связь — сущности, dependencies, parent не затрагиваются.
    - Регистрация вместе с link в registerWriteTools.

    ## Тесты (unlink_tools_test.go)
    - TestUnlinkRelatedTool: link source↔mirror → unlink с обратной стороны (mirror→source) → removed=true, canonical pair, relations источника пусты; повторный unlink того же направления → removed=false и version digest не изменился; no-op с прямой стороны → source.Relations содержит только fixture-связь с bug; tasking_related(mirror) пуст; сущность не повреждена (fresh service.Open: parent/kind сохранены).
    - TestUnlinkRelatedToolErrors: self-link → invalid_argument с entity_id; unknown → not_found; stale expected_version (нулевой digest) → version_conflict; после конфликта связи целы (fresh service.Open: Related(source) содержит bug+host).
    - Проверки: gofmt, go test ./..., go test -race ./internal/mcpserver, go vet, go build, coverage 83.9% (check-coverage OK); unlinkRelatedTool 85%.

    ## Документация
    - README.md: tool в Write-списке + абзац (no-op, коды ошибок).
    - План-документ DOC-01MAC8TJ9VF5KXW9BJE899823Z (7.2): строка про tasking_unlink_related.
created_at: 2026-12-18T14:25:11.034557758Z
updated_at: 2026-12-22T09:49:40.133723628Z
completed_at: 2026-12-22T09:49:40.133723628Z
reopened_at: null
deleted_at: null
---

Добавить typed mutation tool с `id`, `related_id` и optional expected_version, removed=true/false и актуальным списком relations после операции. Удаление касается только связи, сущности и dependencies не меняются; повторный Unlink безопасен, ошибки валидации/version conflict не изменяют Markdown.
