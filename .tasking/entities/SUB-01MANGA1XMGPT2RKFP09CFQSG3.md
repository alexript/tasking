---
schema: 1
id: SUB-01MANGA1XMGPT2RKFP09CFQSG3
kind: subtask
title: Обновить документацию related tools и выполнить проверки
priority: 890
parent: TSK-01MA4RPG9C03XQFS3CPGDPAKJC
depends_on:
    - SUB-01MANGA1XMT6PXD080K76GG9SB
result: docs/mcp-server.md теперь содержит tasking_find_similar, tasking_related, tasking_link_related и tasking_unlink_related с валидными JSON-примерами, defaults, score/reasons, expected_version и no-op/conflict semantics; docs/data-model.md явно различает related_to и depends_on. Все 13 JSON-блоков главы парсятся. go test ./..., go vet ./..., go build . прошли. Coverage 83.7% при минимуме 60%, scripts/check-coverage.sh прошёл. go test -race недоступен на windows/arm64. Коммит e871e09.
created_at: 2026-12-25T02:26:03.3165797Z
updated_at: 2026-12-25T02:42:18.0701696Z
completed_at: 2026-12-25T02:42:18.0701696Z
reopened_at: null
deleted_at: null
---

Обновить пользовательскую документацию четырьмя tools, JSON-примерами и отличием related_to от depends_on; выполнить стандартные проверки и coverage.

<!-- tasking-decompose:fingerprint=3b7958933756e57b9dff88461f5e6a19a6494ce5166a733d51eec3fff9867b68:index=1 -->
