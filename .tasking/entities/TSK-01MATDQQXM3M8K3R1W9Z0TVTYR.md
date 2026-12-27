---
schema: 1
id: TSK-01MATDQQXM3M8K3R1W9Z0TVTYR
kind: task
title: 'Контракт хоста: доменные примитивы и договорённости вызовов'
priority: 20
parent: STO-01MAPSTY1DZS229148FSETJDYD
depends_on:
    - TSK-01MATDQBJKEN3808GQMX945AY0
result: 'Контракт хоста реализован и задокументирован. Код (коммит 48033c0): logic.HostEntity (ID/Kind/ParentID/DependsOn/Children/Deleted/Completed), RegisterEntityPrimitives(engine, snapshot) — примитивы entityExists/entityKind/entityParent/entityDeleted/entityCompleted/entityDependsOn/entityChildren читают снапшот на момент регистрации (стабильный вид правила, копирование подтверждено тестом); Value дополнен конструктором Strings и акцессором Strings() (list-значения через zygomys MakeList/ListToArray); Engine.HasFunction — детекция hook-функций для fallback на встроенное Go-правило. Соглашения зафиксированы: примитивы camelCase, hook-функции <domain>Rule, ошибки *logic.Error{Message, Position}. Тесты host_test.go: все примитивы на фикстуре, отказ от неверных аргументов, стабильность снапшота, HasFunction (fn/binding/missing), Strings round-trip. Документация: раздел «Embedded business logic (lisp)» в docs/development.md (коммит 31d9681) + подраздел «Контракт хоста» в разделе 11 плана проекта (автокоммит 7db5c54). Проверки: gofmt, go test ./..., go vet ./..., go build ., CGO_ENABLED=0 — все пройдены. Примечание: при перезаписи плана в строке про Factors одно слово изменилось («содержат»→«содержит», грамматически нейтрально для имени поля) — зафиксировано здесь явно.'
created_at: 2026-12-27T00:17:18.260728147Z
updated_at: 2026-12-27T00:35:39.826526043Z
completed_at: 2026-12-27T00:35:39.826526043Z
reopened_at: null
deleted_at: null
---

## Что сделать

Контракт хоста для перенесённой логики: доменные примитивы (регистрация Go-функций для lisp), типы Value, договорённости вызовов (имена hook-функций lisp, порядок аргументов, обработка ошибок). API стабилен; документирован в плане проекта (DOC-01MAC8TJ9VF5KXW9BJE899823Z) и docs.

## Проверки

gofmt, go test ./..., go vet ./..., go build .; документ обновлён, валиден (tasking_document_get).
