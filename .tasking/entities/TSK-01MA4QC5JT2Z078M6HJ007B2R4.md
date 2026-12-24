---
schema: 1
id: TSK-01MA4QC5JT2Z078M6HJ007B2R4
kind: task
title: Сценарий потокового ответа и отмены prompt
priority: 700
parent: STO-01MA4Q5N7Z7AXSJDA16RV0H83M
result: 'Добавлен `.tasking/ux/scenarios/agent-stream-cancel.yaml` (version 1): Enter отправляет stream prompt, fake выдаёт first/second chunks и Read fixture tool call; wait + Ctrl-X проверяют persistent busy и отмену, after-cancel prompt принимается, Esc закрывает session/process без поздних обновлений. 9 criteria покрывают chunks/tool call, busy/cancel/new prompt, Esc/no late updates и entity_count=3. `uxAgentSession` расширен streaming/tool-call notifications; тесты проверяют их порядок и существующий Agent lifecycle. Пройдены gofmt, go test ./..., go vet ./..., go build, tasking_validate. Race недоступен на windows/arm64. Код: commit ec55748 Add streaming cancellation UX fixture.'
created_at: 2026-12-18T14:02:27.290894622Z
updated_at: 2026-12-24T22:05:49.5299583Z
completed_at: 2026-12-24T22:05:49.5299583Z
reopened_at: null
deleted_at: null
---

Добавить `agent-stream-cancel`: Enter отправляет prompt, видны persistent spinner, порции streaming output и tool calls без блокировки UI; Ctrl-X отменяет текущий prompt и связанные операции. Проверить новый prompt после отмены, Esc, очистку процесса и отсутствие поздних обновлений закрытого экрана.
