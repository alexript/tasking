---
schema: 1
id: TSK-01MAT8GJAK5DPS1T4TR0C0NB6Y
kind: task
title: Подключение выбранного интерпретатора через адаптер в internal/logic
priority: 20
parent: STO-01MAPSTXDNFM7S3NBA9WS70MWG
depends_on:
    - TSK-01MAT8G77PFJSC2X1ZKETFEWXE
created_at: 2026-12-26T22:46:00.275496157Z
updated_at: 2026-12-26T22:46:35.570596442Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Что сделать

Подключить выбранный интерпретатор (результат TSK-01MAT8G77PFJSC2X1ZKETFEWXE) как библиотеку:

- Добавить зависимость в go.mod; проверить совместимость с CGO_ENABLED=0 (scripts/release.sh).
- Изолировать интерпретатор за узким адаптером в новом пакете internal/logic, чтобы смена интерпретатора не расходилась по кодовой базе.

## Проверки

gofmt, go test ./..., go vet ./..., go build .; сборка с CGO_ENABLED=0.
