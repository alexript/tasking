---
schema: 1
id: TSK-01MA4RM3R41RMRBV0NQGW5NJRM
kind: task
title: Доменные правила related_to
priority: 100
parent: STO-01MA4RJTS3MTK7MBNKYRBBKZN6
result: 'Добавлена доменная модель related_to (коммит e55591a). Entity получил поле RelatedTo и Kind.CanHaveRelations; Validate отклоняет связи для epic/story и self-ссылки. LinkRelated создаёт симметричную many-to-many связь для task/subtask/bug: пара хранится один раз на стороне канонического (меньшего) ID, отсортированно и без дубликатов; повторный Link в любом направлении идемпотентен (created=false, UpdatedAt не меняется). Запрещены self-link, неизвестные ID (ErrEntityNotFound) и неподдерживаемые kind (ErrInvalidRelation); удалённые сущности не связываются до restore, done связываются для аналитических ссылок. UnlinkRelated снимает пару в любом направлении, removed=false для отсутствующей, сущности и DependsOn не меняет. Related читает оба направления (прямое + вычисленное обратное) в отсортированном детерминированном порядке, Clone копирует RelatedTo. Связи не влияют на dependencies/readiness/completion/PickWork (покрыто тестом). Добавлены 5 l10n-ключей в 9 локалях. Тесты: relations_test.go (7 сценариев). gofmt, go test ./..., -race (domain/storage/service), vet, build и coverage 83.8% (минимум 60%) проходят.'
created_at: 2026-12-18T14:24:16.132244493Z
updated_at: 2026-12-21T10:12:12.846962794Z
completed_at: 2026-12-21T10:12:12.846962794Z
reopened_at: null
deleted_at: null
---

Добавить симметричную many-to-many связь для task/subtask/bug с запретом self-link, unsupported kind и неизвестных ID. Повторный Link идемпотентен, направление вызова не меняет результат; удалённые сущности не связываются до restore, done допускаются для аналитических ссылок. Связь не влияет на dependencies/readiness/completion/PickWork.
