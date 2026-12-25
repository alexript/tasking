---
schema: 1
id: BUG-01MAN9E5G8TCGA8X0CS7X2N7Z0
kind: bug
title: Повторный apply декомпозиции зависает в stdio при полном go test
priority: 900
parent: TSK-01MA4SS7F4VC4XV54JC2Q18C9V
result: 'Однократный пропуск ответа повторно не воспроизвёлся: 5 последовательных stdio-сценариев, полный пакет mcpserver и полный go test ./... прошли. Подтверждён и исправлен дефект тестового контроля: дочерний MCP-процесс запускался через exec.Command, а 45-секундный контекст ограничивал только Connect. Теперь используется exec.CommandContext, поэтому зависший процесс будет остановлен по таймауту вместо 10-минутного ожидания общего таймаута пакета. go vet ./... и go build . прошли. Коммит 2b67c00.'
created_at: 2026-12-25T00:25:58.0248214Z
updated_at: 2026-12-25T01:10:50.8498125Z
completed_at: null
reopened_at: 2026-12-25T01:10:50.8498125Z
deleted_at: null
---

При полном `go test ./...` на windows/arm64 тест `TestDecompositionStdioEndToEnd` завис на повторном вызове `tasking_decompose_task` после успешного apply (`internal/mcpserver/decompose_stdio_test.go:99`). Общий тестовый таймаут 10m прервал пакет `internal/mcpserver`; стек показывает ожидание ответа MCP в `ClientSession.CallTool`. Изолированный запуск `go test ./internal/mcpserver -run TestDecompositionStdioEndToEnd -count=1 -timeout 90s` проходил. Нужно воспроизвести под нагрузкой, определить причину отсутствия ответа сервера и устранить зависание либо дефект тестовой синхронизации. Блокирует обязательный полный прогон и завершение сквозных тестов декомпозиции.
