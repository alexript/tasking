---
schema: 1
id: TSK-01MA4RNSA1M14D26PMWJCCY7F2
kind: task
title: MCP tasking_link_related
priority: 400
parent: STO-01MA4RJV4GEN2V74FHGMGBVMJB
related_to:
    - TSK-01MA4RNSBTY9Z97JW460RMXXF5
result: |-
    Реализован typed mutation tool tasking_link_related (коммит 642a5b2).

    ## Что сделано
    - internal/mcpserver/link_tools.go: LinkRelatedInput {id, related_id, expected_version (version сущности id)} → LinkRelatedOutput {created, pair {holder, other}, source, other}. Связывание через service.LinkRelatedWithVersion (mutate link_related с project lock, expected_version → version_conflict). Canonical pair через общий relatedPair (holder — лексикографически меньший ID). Output возвращает свежие EntityView обеих сторон с версиями. Идемпотентность: domain.LinkRelated возвращает created=false для существующей пары в любом направлении без записи.
    - Регистрация в registerWriteTools (s.registerLinkRelatedTool()).
    - Ошибки через существующие коды: self-link/wrong kind (epic/story с обеих сторон)/deleted → invalid_argument (domain.ErrInvalidRelation), unknown id/related_id → not_found, stale expected_version → version_conflict; без частичной записи (mutate атомарен). Dependencies и parent не меняются.

    ## Тесты (link_tools_test.go)
    - TestLinkRelatedTool: link A→B → created=true, canonical pair (holder=min), source/other views; связь видна с обеих сторон через tasking_related; dependencies не тронуты (Blocks пустые); повторный link → created=false и version digest не изменился; обратный вызов B→A → created=false.
    - TestLinkRelatedToolErrors: self-link → invalid_argument с entity_id; epic как источник → invalid_argument; story как получатель → invalid_argument; unknown → not_found; stale expected_version (нулевой digest) → version_conflict; после конфликта связи не имеют частичной записи (свежий service.Open: Related(source) содержит ровно bug+host, Related(host) содержит source).
    - Проверки: gofmt, go test ./..., go test -race ./internal/mcpserver, go vet, go build, coverage 83.8% (check-coverage OK).

    ## Документация
    - README.md: tool добавлен в Write-список + абзац про идемпотентность и коды ошибок.
    - План-документ DOC-01MAC8TJ9VF5KXW9BJE899823Z (7.2): строка про tasking_link_related.
created_at: 2026-12-18T14:25:10.977851068Z
updated_at: 2026-12-22T09:44:13.449476474Z
completed_at: 2026-12-22T09:44:13.449476474Z
reopened_at: null
deleted_at: null
---

Добавить typed mutation tool с `id`, `related_id` и optional expected_version. Output возвращает canonical pair, created=true/false, updated entity/version и обе стороны связи; вызов A→B и B→A идемпотентен. Self-link, deleted, unknown, wrong kind и version conflict маппируются в существующие структурированные коды без частичной записи.
