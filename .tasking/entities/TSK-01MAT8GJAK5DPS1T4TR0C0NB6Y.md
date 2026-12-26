---
schema: 1
id: TSK-01MAT8GJAK5DPS1T4TR0C0NB6Y
kind: task
title: Подключение выбранного интерпретатора через адаптер в internal/logic
priority: 20
parent: STO-01MAPSTXDNFM7S3NBA9WS70MWG
depends_on:
    - TSK-01MAT8G77PFJSC2X1ZKETFEWXE
result: 'zygomys v9.6.4 (github.com/glycerine/zygomys/v9) подключён как библиотека. Изоляция: новый пакет internal/logic экспортирует только Engine с методами New/Load/Eval — типы zygomys (Zlisp, Sexp) не покидают пакет, смена интерпретатора не расходится по кодовой базе. Тесты адаптера: TestEngineEval, TestEngineLoadError, TestEngineEvalError. Проверки: gofmt, go test ./... (все пакеты, включая internal/logic), go vet ./..., go build . — пройдены; сборка с CGO_ENABLED=0 дала статический бинарь (совместимо со scripts/release.sh). Коммит: 0064d76 (go.mod, go.sum, internal/logic/engine.go, engine_test.go).'
created_at: 2026-12-26T22:46:00.275496157Z
updated_at: 2026-12-26T22:59:46.719815257Z
completed_at: 2026-12-26T22:59:46.719815257Z
reopened_at: null
deleted_at: null
---

## Что сделать

Подключить выбранный интерпретатор (результат TSK-01MAT8G77PFJSC2X1ZKETFEWXE) как библиотеку:

- Добавить зависимость в go.mod; проверить совместимость с CGO_ENABLED=0 (scripts/release.sh).
- Изолировать интерпретатор за узким адаптером в новом пакете internal/logic, чтобы смена интерпретатора не расходилась по кодовой базе.

## Проверки

gofmt, go test ./..., go vet ./..., go build .; сборка с CGO_ENABLED=0.
