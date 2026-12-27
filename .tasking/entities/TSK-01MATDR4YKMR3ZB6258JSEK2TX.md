---
schema: 1
id: TSK-01MATDR4YKMR3ZB6258JSEK2TX
kind: task
title: 'Итерация 1: правила готовности из lisp через хост-примитивы'
priority: 30
parent: STO-01MAPSTY1DZS229148FSETJDYD
depends_on:
    - TSK-01MATDQQXM3M8K3R1W9Z0TVTYR
result: 'Итерация 1 выполнена (коммит de45f91). Правила готовности исполняются из lisp: builtin/readiness.lisp определяет readinessRule(id) — композицию из хост-примитивов entityHidden/entityDone/entityBlockedCount/entityActiveChildCount; графовые алгоритмы (hidden по цепочке родителей, вычисляемое done с мемоизацией и reopened-правилом, blocked-зависимости с пропуском скрытых и учётом отсутствующих) — в Go-снапшоте (host.go, зеркалят доменные алгоритмы, сравнение RFC3339 лексикографически). EntityView.Readiness(id): lisp-hook при наличии (с валидацией состояния), иначе встроенная Go-композиция — поведение не зависит от переопределения. DomainView адаптирует map[domain.ID]*domain.Entity в host-вид. Parity: TestReadinessRuleMatchesDomain и TestReadinessFallbackMatchesDomain сверяют оба пути с domain.EntityState на фикстуре, покрывающей все ветки (ready/blocked/open/marker-done/done-по-детям/hidden/удалённая-зависимость/отсутствующая-зависимость/cycle/reopened-контейнер); тесты домена не менялись и проходят. Замер (111 сущности, 10 story × 10 task с цепочками зависимостей): domain.EntityState — 366 мкс полный проход (~3,3 мкс/сущность), lisp Readiness — 1092 мкс (~9,8 мкс/сущность), ~3x; вывод: для интерактивной оценки приемлемо, для внутренних циклов индекса — включать с кэшированием, hot-path проекта в этой итерации не переключался. Проверки: gofmt, go test ./..., go test -race ./internal/logic/, go vet ./..., go build ., CGO_ENABLED=0 — все пройдены.'
created_at: 2026-12-27T00:17:31.60309252Z
updated_at: 2026-12-27T00:45:24.289518406Z
completed_at: 2026-12-27T00:45:24.289518406Z
reopened_at: null
deleted_at: null
---

## Что сделать

Первая итерация переноса: правила готовности (ready/blocked) из lisp-исходников в базовой папке, исполняемые через хост-примитивы. Поведение и доменные инварианты не меняются — существующие тесты домена проходят без изменений. Замер производительности hot-path до/после на реалистичных данных.

## Проверки

gofmt, go test ./... (тесты домена без изменений), go test -race ./..., go vet ./..., go build .; отчёт о замере производительности в result.
