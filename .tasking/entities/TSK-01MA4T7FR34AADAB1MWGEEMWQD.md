---
schema: 1
id: TSK-01MA4T7FR34AADAB1MWGEEMWQD
kind: task
title: Durable pending journal и восстановление коммитов
priority: 0
parent: STO-01MA4T5D5RK04NT5KRHFPA82QJ
result: Добавлен durable `gitcommit.Journal` в `$XDG_STATE_HOME/tasking/projects/<hash>/git-journal`, вне project resources и Git tree. JSON-записи содержат schema, стабильный OPR-ULID, полный ChangeSet и rendered CommitRequest, SHA-256 resource digest, base HEAD, pending/conflict/committed, hashes/error и timestamps. Запись атомарна и защищена flock; strict load отклоняет unknown fields, ID/digest mismatch и повреждённые данные. Повторный failure с тем же digest/message обновляет активную запись вместо дубликата. `Retry` использует актуальный HEAD после conflict, не выполняет resource mutation и сохраняет новую ошибку; `RetryPending` поддерживает восстановление при следующей записи/запуске. Повтор committed — no-op без дубликата коммита; успешные записи остаются мягкой историей без purge. Diagnostics показывает активные pending/conflict с operation ID, operation и digest. Тесты проверяют reload из нового Journal instance, XDG-размещение, дедупликацию, committed no-op, conflict retry с parent на внешнем коммите, сохранность user tree/resource file и digest tampering. PLAN обновлён. Пройдены `go test ./...`, `go test -race ./...`, `go vet ./...`, `go build .`; покрытие 84.2%, `internal/gitcommit` 77.6%.
created_at: 2026-12-18T14:52:19.587615697Z
updated_at: 2026-12-18T17:21:56.964184151Z
completed_at: 2026-12-18T17:21:56.964184151Z
deleted_at: null
---

Сохранять ChangeSet и rendered message в durable pending journal при Git failure с operation ID, resource digest, base HEAD и статусом committed/pending/conflict. Повторять на следующей записи/запуске без повторного resource mutation и дубликатов, выводить pending в diagnostics, позволять явный retry после исправления; журнал вне коммитимых ресурсов, успешные записи очищаются мягко/ротацией без purge пользовательских данных.
