---
schema: 1
id: TSK-01MAT8GWX4XV5ZDEFMWJA0WR3E
kind: task
title: 'Прототип хоста: Go-примитивы, вызов lisp из Go, ошибки с позицией'
priority: 30
parent: STO-01MAPSTXDNFM7S3NBA9WS70MWG
depends_on:
    - TSK-01MAT8GJAK5DPS1T4TR0C0NB6Y
result: 'Контракт хоста реализован в internal/logic: (1) Register(name, primitive) — регистрация Go-примитивов, вызываемых из lisp (имена — camelCase, дефисы токенизируются как минус); (2) Call(function, args...Value) — типизированный вызов lisp-функций из Go без перепарсинга (FindObject + Apply); (3) непрозрачный Value с конструкторами Int/Str/Bool и акцессорами Int/String/Bool/StringForm; (4) Error{Message, Position} — runtime-ошибки с позицией из стек-трейса интерпретатора ("__main:16"), синтаксические ошибки несут строку в сообщении; типы zygomys остаются внутри пакета. Тесты: RegisterPrimitive, CallWithArgs, CallReturnsTypedValue, CallUndefinedFunction, CallNonFunction, RuntimeErrorCarriesPosition, ValueAccessors + прежние Eval/LoadError/EvalError. Проверки: gofmt, go test ./... (включая internal/logic), go vet ./..., go build ., сборка CGO_ENABLED=0 — статический бинарь — все пройдены. Коммит: 217ffe8.'
created_at: 2026-12-26T22:46:11.108282559Z
updated_at: 2026-12-26T23:06:40.309265551Z
completed_at: 2026-12-26T23:06:40.309265551Z
reopened_at: null
deleted_at: null
---

## Что сделать

Прототип хоста в internal/logic:

- Регистрация тестовых Go-примитивов в интерпретаторе.
- Вызов lisp-функции из Go с передачей аргументов.
- Возврат значений и ошибок с позицией в исходнике (контракт адаптера).

## Проверки

gofmt, go test ./... (тесты адаптера), go vet ./..., go build .
