---
schema: 1
id: BUG-01MA59D40JEFQ7B5SG3XZ0RZRM
kind: bug
title: 'MCP: несовместимая версия процесса выдаёт invalid_project вместо диагностики обновления'
priority: 5
parent: TSK-01MA4RPG7MSP6DP3GV6CFZESE2
result: 'Добавлен storage capability handshake до strict YAML decode. Current capabilities: entity.result и entity.reopened_at; non-null unsupported/unknown fields и schema mismatch формируют ErrStorageIncompatible с actual/supported schema и sorted required/supported capabilities. Nullable unsupported/unknown null keys sanitized перед strict legacy decode, core null сохраняются; schema проверяется до типов. Project агрегирует несовместимость всех файлов в один объект без parse/path flood и вторичных missing-parent issues. Все project writes, включая entity/documents, config Save/Reset, UX resources/baseline, блокируются под project lock без изменения файлов. MCP structured error: storage_incompatible, storage_schema, supported_schema, required_capabilities, supported_capabilities (включая []), server_version, restart/update action и одна violation без paths. tasking_validate, CLI doctor и TUI Diagnostics показывают компактную причину. Protocol regression имитирует старый decoder ограниченным capability set, проверяет raw JSON keys, rejected update, diagnostics и успешный close/reconnect текущего сервера с повторной записью. Добавлены strict legacy/null, schema2 unknown/type, aggregate и все write-path тесты. Две итерации ревью устранили null strict decode, config/UX guard bypass, late schema и omitted empty fields; финальных блокеров нет. README/PLAN обновлены. Пройдены gofmt, git diff --check, go test ./..., go test -race ./..., go vet ./..., go build . и coverage: total 84.0%, storage 80.3%, service 86.0%, mcpserver 90.0%.'
created_at: 2026-12-18T19:17:32.8183537Z
updated_at: 2026-12-18T22:36:54.879625387Z
completed_at: 2026-12-18T22:36:54.879625387Z
deleted_at: null
---

## Наблюдаемое поведение
После появления поля `result` уже запущенный старый MCP-процесс отклонял операции с `invalid_project`: каждый файл с новым полем выдавал `field result not found in type storage.frontMatter`. Один запрос возвращал длинный список ошибок разбора сущностей. При этом текущий бинарник выполнял `doctor` с `valid: true`; проблема была в несовместимости работающего сервера и более нового хранилища, но по ответу MCP это было трудно отличить от повреждения проекта.

## Ожидаемое поведение
Сервер должен распознавать неподдерживаемую версию или набор полей хранилища до выполнения записи и возвращать компактную typed-ошибку: код несовместимости, версию схемы/возможностей, версию сервера и понятное действие — перезапустить или обновить MCP-процесс. Валидный проект не должен представляться как набор независимых parse errors только из-за несовместимой версии клиента-сервера.

## Исправление
Определить version/capability handshake между MCP-сервером и хранилищем, включая обратную совместимость необязательных полей. Добавить классификатор ошибки несовместимости и диагностическое сообщение без массового дублирования paths. Операции записи должны оставаться заблокированными до перезапуска совместимой версии, read-only diagnostics должны объяснять причину.

Добавить protocol-тест со старым серверным декодером и fixture нового хранилища, проверки structured error и сценарий успешного перезапуска текущего бинарника. Обновить пользовательскую документацию по обновлению запущенного MCP.
