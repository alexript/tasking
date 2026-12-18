---
schema: 1
id: TSK-01MA4T92AYKP1CH5PR4JXE0T30
kind: task
title: Коммиты документов и конфигурации
priority: 0
parent: STO-01MA4T5DANJ5C4T87882QKRX32
result: 'Document create/update/delete подключены к общему ChangeSet/WriteDecorator с canonical Markdown, DOC-ID, entity_id, operation `document.*` и одним коммитом; no-op/read-only не вызывают Git. `config.SaveResource` и `ResetProjectOverrideResource` возвращают точный project ChangeSet с operation `config`, canonical YAML и отсортированными изменёнными ключами без значений. User XDG Save использует atomic write без ChangeSet и не коммитится. `Service.SaveConfiguration`/`ResetConfiguration` выполняют project lock → decorator; TUI Settings Save/Reset переведены на них. `Service.ApplyConfig` и configuredCommitter динамически применяют effective enabled/templates/signatures: отключающее project-изменение получает последний коммит по прежнему значению, после reload entity/document/config операции прекращают коммиты. Изменение template применяется к следующему сообщению; Reset даёт минимальный deterministic diff и config-коммит. Тесты покрывают document CRUD/no-op/read-only, DOC/entity IDs, key-only config messages, user XDG exclusion, no-op Save, Reset, disabling и следующий template. README/PLAN обновлены. Пройдены `go test ./...`, `go test -race ./...`, `go vet ./...`, `go build .`; покрытие 84.1%, service 85.2%.'
created_at: 2026-12-18T14:53:11.390645162Z
updated_at: 2026-12-18T18:23:57.457737241Z
completed_at: 2026-12-18T18:23:57.457737241Z
deleted_at: null
---

Фиксировать document create/update/delete как один коммит с DOC-ID и entity_id, а project config Save — как config commit с перечнем ключей без вывода чувствительных значений. User XDG config, CLI/session overrides и XDG state не включаются; изменение шаблона применяется по явно зафиксированному правилу к новому сообщению, Reset project создаёт минимальный детерминированный diff.
