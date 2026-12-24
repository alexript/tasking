---
schema: 1
id: TSK-01MA4QC5MSN0843YHG4EP7EMZ3
kind: task
title: Сценарий ошибки и переподключения агента
priority: 700
parent: STO-01MA4Q5N7Z7AXSJDA16RV0H83M
result: 'Добавлен `.tasking/ux/scenarios/agent-reconnect.yaml` (version 1): fail-start ошибается только при первом startup сессии; Ctrl-R затем запускает тот же fixture, disconnect вызывает prompt error, повторный Ctrl-R восстанавливает тот же entity context и ввод без дублирования процессов. Цель также покрывает остановку spinner и Esc в error/connected states. 8 criteria проверяют startup/prompt errors, не-busy, оба reconnect, stable context, Esc и entity_count=3. Добавлен прямой тест failed startup → successful reconnect → prompt/close; все Agent и UX тесты, go test ./..., vet и build проходят. Race недоступен на windows/arm64. Код: commit 43b1535 Add agent reconnect UX fixture.'
created_at: 2026-12-18T14:02:27.353605681Z
updated_at: 2026-12-24T22:12:43.7671772Z
completed_at: 2026-12-24T22:12:43.7671772Z
reopened_at: null
deleted_at: null
---

Добавить `agent-reconnect`: тестовый агент завершается или возвращает ошибку во время startup/prompt; UI показывает понятный сбой и прекращает spinner. Ctrl-R переподключается с тем же entity/project context, восстанавливает ввод и не дублирует процессы; Esc остаётся доступным в ошибочном состоянии.
