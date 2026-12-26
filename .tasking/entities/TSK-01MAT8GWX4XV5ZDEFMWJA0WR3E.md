---
schema: 1
id: TSK-01MAT8GWX4XV5ZDEFMWJA0WR3E
kind: task
title: 'Прототип хоста: Go-примитивы, вызов lisp из Go, ошибки с позицией'
priority: 30
parent: STO-01MAPSTXDNFM7S3NBA9WS70MWG
depends_on:
    - TSK-01MAT8GJAK5DPS1T4TR0C0NB6Y
created_at: 2026-12-26T22:46:11.108282559Z
updated_at: 2026-12-26T22:46:36.016818336Z
completed_at: null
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
