---
schema: 1
id: SUB-01MAMYTDNJBRQT10ZQT0YMTX67
kind: subtask
title: Добавить управляемые storage mutations в UX harness
priority: 700
parent: TSK-01MA4QAGBT6XZ915E8NN20EM08
result: 'Добавлено действие `storage_write` в `ux.Action` и `UXActionInput`: path ограничен одним Markdown-файлом непосредственно в `.tasking/entities`, запрещены absolute/traversal/backslash/nested/non-md. Driver выполняет атомарную запись через storage.WriteFileAtomic, затем Service.Reload и App.Refresh через UX event loop. Действие доступно в `tasking_ux_action` и replay. Тесты покрывают JSON и unsafe paths, malformed Markdown → Diagnostics error → repaired Markdown → r → Storage is valid, а также реальный stdio MCP вызов, replay и baseline. Документация описывает storage_write и расширенные fixtures. Пройдены gofmt, go test ./..., go vet ./..., go build. Race недоступен на windows/arm64. Код: commit b233d60 Add controlled storage writes to UX harness.'
created_at: 2026-12-24T21:20:25.2660989Z
updated_at: 2026-12-24T21:38:02.1540505Z
completed_at: 2026-12-24T21:38:02.1540505Z
reopened_at: null
deleted_at: null
---

Добавить изолированный способ вносить malformed Markdown, invalid parent/dependency, duplicate ID и cycle и затем восстанавливать файл через управляемое действие. Не давать исследователю прямой доступ к TUI internals; покрыть действие протокольными и TUI тестами.

<!-- tasking-decompose:fingerprint=cf89a74daceb54d00ca3dcb43cb04a3a8735af82b299d8675e14d59280d2d1bf:index=0 -->
