---
schema: 1
id: TSK-01MATDQQXM3M8K3R1W9Z0TVTYR
kind: task
title: 'Контракт хоста: доменные примитивы и договорённости вызовов'
priority: 20
parent: STO-01MAPSTY1DZS229148FSETJDYD
depends_on:
    - TSK-01MATDQBJKEN3808GQMX945AY0
created_at: 2026-12-27T00:17:18.260728147Z
updated_at: 2026-12-27T00:18:04.774400593Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Что сделать

Контракт хоста для перенесённой логики: доменные примитивы (регистрация Go-функций для lisp), типы Value, договорённости вызовов (имена hook-функций lisp, порядок аргументов, обработка ошибок). API стабилен; документирован в плане проекта (DOC-01MAC8TJ9VF5KXW9BJE899823Z) и docs.

## Проверки

gofmt, go test ./..., go vet ./..., go build .; документ обновлён, валиден (tasking_document_get).
