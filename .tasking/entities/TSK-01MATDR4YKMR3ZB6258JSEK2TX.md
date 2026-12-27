---
schema: 1
id: TSK-01MATDR4YKMR3ZB6258JSEK2TX
kind: task
title: 'Итерация 1: правила готовности из lisp через хост-примитивы'
priority: 30
parent: STO-01MAPSTY1DZS229148FSETJDYD
depends_on:
    - TSK-01MATDQQXM3M8K3R1W9Z0TVTYR
created_at: 2026-12-27T00:17:31.60309252Z
updated_at: 2026-12-27T00:18:05.102974277Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Что сделать

Первая итерация переноса: правила готовности (ready/blocked) из lisp-исходников в базовой папке, исполняемые через хост-примитивы. Поведение и доменные инварианты не меняются — существующие тесты домена проходят без изменений. Замер производительности hot-path до/после на реалистичных данных.

## Проверки

gofmt, go test ./... (тесты домена без изменений), go test -race ./..., go vet ./..., go build .; отчёт о замере производительности в result.
