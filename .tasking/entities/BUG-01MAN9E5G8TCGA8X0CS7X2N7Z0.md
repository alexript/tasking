---
schema: 1
id: BUG-01MAN9E5G8TCGA8X0CS7X2N7Z0
kind: bug
title: Повторный apply декомпозиции зависает в stdio при полном go test
priority: 900
parent: TSK-01MA4SS7F4VC4XV54JC2Q18C9V
result: 'Устранена воспроизведённая причина deadlock: Service.PlanDecomposition держал RLock и вызывал Service.Version с повторным RLock; ожидающий writer между ними блокировал обе стороны. Новый TestPlanDecompositionConcurrentUpdate до исправления стабильно упал по 10-секундному watchdog, после чтения версии напрямую из защищённого snapshot прошёл 5 раз. stdio decomposition прошёл 2 раза, затем полный go test ./... под нагрузкой прошёл. go vet ./... и go build . прошли. Коммит f7c7f9e.'
created_at: 2026-12-25T00:25:58.0248214Z
updated_at: 2026-12-25T01:53:23.8946819Z
completed_at: 2026-12-25T01:53:23.8946819Z
reopened_at: 2026-12-25T01:45:09.2498553Z
deleted_at: null
---

При полном `go test ./...` на windows/arm64 тест `TestDecompositionStdioEndToEnd` завис на повторном вызове `tasking_decompose_task` после успешного apply (`internal/mcpserver/decompose_stdio_test.go:99`). Общий тестовый таймаут 10m прервал пакет `internal/mcpserver`; стек показывает ожидание ответа MCP в `ClientSession.CallTool`. Изолированный запуск `go test ./internal/mcpserver -run TestDecompositionStdioEndToEnd -count=1 -timeout 90s` проходил. Нужно воспроизвести под нагрузкой, определить причину отсутствия ответа сервера и устранить зависание либо дефект тестовой синхронизации. Блокирует обязательный полный прогон и завершение сквозных тестов декомпозиции.
