---
schema: 1
id: TSK-01MA4T92AYKP1CH5PR4JXE0T30
kind: task
title: Коммиты документов и конфигурации
priority: 0
parent: STO-01MA4T5DANJ5C4T87882QKRX32
created_at: 2026-12-18T14:53:11.390645162Z
updated_at: 2026-12-18T15:18:28.882984262Z
completed_at: null
deleted_at: null
---

Фиксировать document create/update/delete как один коммит с DOC-ID и entity_id, а project config Save — как config commit с перечнем ключей без вывода чувствительных значений. User XDG config, CLI/session overrides и XDG state не включаются; изменение шаблона применяется по явно зафиксированному правилу к новому сообщению, Reset project создаёт минимальный детерминированный diff.
