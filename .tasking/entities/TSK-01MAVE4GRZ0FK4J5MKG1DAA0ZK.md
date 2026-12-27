---
schema: 1
id: TSK-01MAVE4GRZ0FK4J5MKG1DAA0ZK
kind: task
title: MCP-инструменты чтения слоёв исходников
priority: 10
parent: STO-01MARJ78TSHVEAZ6SEZBH882N2
result: 'MCP-инструменты чтения слоёв реализованы (коммит cab5ac0). Service: ReadLogicSource(layer, name) — файл любого слоя с контентом, ошибка при неизвестном слое/файле; чтение только через сервис, каталоги напрямую не трогаются. Новые инструменты (internal/mcpserver/logic_tools.go, регистрация в NewWithConfig): tasking_logic_list — файлы слоёв с числом строк, определения со слоем/файлом/строкой и флагом winner (эффективное происхождение имени), load-issues слоёв; опциональный фильтр layer. tasking_logic_read (layer, file) — содержимое исходника; невалидный слой и отсутствующий файл возвращают структурированные ошибки (classifyError: код, сообщение, версии). tasking_logic_diagnostics — единый журнал (severity, category, layer, file, position, definition, message) с опциональным фильтром по слою. Типизированные схемы ввода/вывода генерируются из структур, stdout не используется (логи в stderr по образцу сервера). Тесты — реальные stdio-сеансы (connectTestServerWithService, testutil.CallTool): регистрация и схемы трёх инструментов, список файлов/определений и фильтр слоя, load-issue нечитаемого слоя, чтение проектного и встроенного исходников, структурированные ошибки (invalid layer с перечнем допустимых, missing file с именем файла), журнал диагностики и фильтр. Проверки: go test ./..., race (mcpserver/service), vet, build — зелёные. Глава docs/mcp-server.md дополнена разделом инструментов логики. Разблокирована задача «MCP-инструменты validate и reload».'
created_at: 2026-12-27T09:43:31.35943289Z
updated_at: 2026-12-27T17:03:45.420486769Z
completed_at: 2026-12-27T17:03:45.420486769Z
reopened_at: null
deleted_at: null
---

MCP-инструменты чтения по образцу существующих tasking_*: перечисление файлов и определений по слоям, чтение исходника, получение диагностики (файл, слой, позиция, причина). Типизированные схемы ввода/вывода, структурированные коды ошибок, журналирование без stdout. Часть истории STO-01MARJ78TSHVEAZ6SEZBH882N2.
