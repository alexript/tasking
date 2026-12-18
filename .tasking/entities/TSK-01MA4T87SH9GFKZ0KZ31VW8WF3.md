---
schema: 1
id: TSK-01MA4T87SH9GFKZ0KZ31VW8WF3
kind: task
title: Автор, committer и метаданные коммита
priority: 0
parent: STO-01MA4T5D7H8GXQX7X1J42B6XYP
result: Добавлены `gitcommit.Options` и `NewWithOptions` с Tasking author/committer overrides и injectable clock. `signatures` разрешает поля в порядке request → Tasking overrides → Git author/committer → user.name/user.email, поддерживает частичные overrides и fallback committer к author; одно clock-значение применяется к обеим подписям. Отсутствие обязательных name/email возвращает typed `ErrAuthorNotConfigured` без ref update и сохраняется как JournalPending. Подпись вычисляется после tree/no-op проверки, поэтому идемпотентный вызов не требует author config. Overrides создают только новые commit objects и не изменяют старые. Result возвращает commit hash, tree hash, message, sorted committed paths и Created. Тесты проверяют одинаковые hashes на двух репозиториях при fixed clock/config/content, Git defaults, Tasking/request precedence, неизменность прежнего коммита, missing identity/pending и no-op без config. README/PLAN обновлены. Пройдены `go test ./...`, `go test -race ./...`, `go vet ./...`, `go build .`; общее покрытие 84.3%, `internal/gitcommit` 78.6%.
created_at: 2026-12-18T14:52:44.209460061Z
updated_at: 2026-12-18T17:49:03.563400148Z
completed_at: 2026-12-18T17:49:03.563400148Z
deleted_at: null
---

По умолчанию читать user.name/user.email из Git config, разрешать Tasking-specific author/committer overrides без токенов и менять только новые коммиты. В Signature передавать время из injectable clock, в Result возвращать commit hash, tree hash, message и committed paths; тесты с фиксированным временем проверяют воспроизводимость, отсутствие author config даёт явный typed error/pending.
