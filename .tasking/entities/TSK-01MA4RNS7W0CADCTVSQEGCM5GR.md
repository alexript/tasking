---
schema: 1
id: TSK-01MA4RNS7W0CADCTVSQEGCM5GR
kind: task
title: MCP tasking_related
priority: 300
parent: STO-01MA4RJV4GEN2V74FHGMGBVMJB
related_to:
    - TSK-01MA4RNSA1M14D26PMWJCCY7F2
result: 'Коммит 14bf930. Typed read tool tasking_related (internal/mcpserver/related_tools.go, регистрация в read_tools.go): вход {id}, выход {source, relations[{entity, pair{holder, other}}]}. Relations агрегируются через service.Related/domain.Related независимо от направления хранения, pair.holder — канонический (лексикографически меньший) ID пары; summaries отсортированы по ID (детерминированно, повторный вызов воспроизводит порядок). Deleted-связанный возвращается с реальным state=deleted и deleted_at без скрытия; пустой список для entity без связей; unknown ID → not_found, epic/story → invalid_argument с entity_id. Тесты (related_tools_test.go): прямое и обратное чтение, hand-written non-canonical хранение (файл большей стороны с related_to, перезагрузка через Reload), пустой список, deleted counterpart, not_found/invalid_argument, стабильность порядка; tasking_related добавлен в список read tools TestReadOnlyTools. README: добавлен tasking_related в список Read-инструментов и описание поведения; заодно закрыт пробел — tasking_find_similar отсутствовал в списке Read-инструментов README. Проверки: gofmt, go build, go vet, go test ./... (чисто), go test -race по mcpserver/service/domain.'
created_at: 2026-12-18T14:25:10.908035348Z
updated_at: 2026-12-22T08:23:29.457591043Z
completed_at: 2026-12-22T08:23:29.457591043Z
reopened_at: null
deleted_at: null
---

Добавить typed read tool по `id` с relations независимо от направления хранения, canonical pair IDs и entity summaries, отсортированные детерминированно. Возвращать deleted state связанного элемента без подмены его данных; отсутствие связей — пустой список, unsupported kind/unknown ID — единая ошибка схемы.
