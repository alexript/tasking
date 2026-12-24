---
schema: 1
id: SUB-01MAN02P3CDCHT33N9RAD4G193
kind: subtask
title: Добавить встроенный ACP agent fixture
priority: 700
parent: TSK-01MA4QC5BGVY2TEF222ZF6RBB3
result: 'Добавлен встроенный `uxAgentSession` для isolated UX projects с configured agents: startup без внешнего процесса, streaming SessionNotification с полным prompt, wait/cancel, disconnect error, close и reconnect через тот же factory. `contextPromptSession` теперь использует общий promptSession interface, поэтому fake и реальный ACP session используют один путь. Fake вызывает настоящий `acpclient.EntityContext`. Тесты проверяют project-only контекст без selected ID, entity ID/parent/title/prompt, cancel и close; существующие Agent lifecycle тесты проходят. Документация обновлена. Пройдены gofmt, go test ./..., go vet ./..., go build. Race недоступен на windows/arm64. Код: commit 5d543aa Add in-process ACP fixtures for UX sessions.'
created_at: 2026-12-24T21:42:24.6204454Z
updated_at: 2026-12-24T21:50:02.7567032Z
completed_at: 2026-12-24T21:50:02.7567032Z
reopened_at: null
deleted_at: null
---

Добавить изолированный fake ACP session для agents из fixture configuration: startup, prompt/streaming output, cancel, reconnect и close без внешнего процесса. Использовать реальный EntityContext и покрыть project/entity контекст и жизненный цикл тестами.

<!-- tasking-decompose:fingerprint=8d2b035be98b5dabb28fcdeff67e5b3a2c02eea56e41fca8514105f9e1c31b2c:index=0 -->
