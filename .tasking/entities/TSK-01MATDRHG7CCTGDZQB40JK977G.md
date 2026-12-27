---
schema: 1
id: TSK-01MATDRHG7CCTGDZQB40JK977G
kind: task
title: 'Итерации 2+: зависимости/циклы, завершение, иерархия, валидация'
priority: 40
parent: STO-01MAPSTY1DZS229148FSETJDYD
depends_on:
    - TSK-01MATDR4YKMR3ZB6258JSEK2TX
created_at: 2026-12-27T00:17:44.455906678Z
updated_at: 2026-12-27T09:12:26.134818715Z
completed_at: 2026-12-27T09:12:26.134818715Z
reopened_at: null
deleted_at: null
---

## Что сделать

Последующие итерации переноса доменных правил на lisp по списку из инвентаризации (TSK-01MATDQBJKEN3808GQMX945AY0): зависимости и циклы, правила завершения, иерархия, валидация — от менее критичных к критичным. Каждая итерация: lisp-исходники + хост-примитивы, тесты домена без изменений, замер производительности.

## Проверки

gofmt, go test ./..., go test -race ./..., go vet ./..., go build .; итоговый отчёт по итерациям в result.
