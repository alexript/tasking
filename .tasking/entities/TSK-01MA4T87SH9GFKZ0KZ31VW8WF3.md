---
schema: 1
id: TSK-01MA4T87SH9GFKZ0KZ31VW8WF3
kind: task
title: Автор, committer и метаданные коммита
priority: 0
parent: STO-01MA4T5D7H8GXQX7X1J42B6XYP
created_at: 2026-12-18T14:52:44.209460061Z
updated_at: 2026-12-18T15:18:28.568500618Z
completed_at: null
deleted_at: null
---

По умолчанию читать user.name/user.email из Git config, разрешать Tasking-specific author/committer overrides без токенов и менять только новые коммиты. В Signature передавать время из injectable clock, в Result возвращать commit hash, tree hash, message и committed paths; тесты с фиксированным временем проверяют воспроизводимость, отсутствие author config даёт явный typed error/pending.
