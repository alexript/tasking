---
schema: 1
id: SUB-01MAP6WT4Q1SGNH32ETZ9T3DMR
kind: subtask
title: Декомпозиция stageSubtaskBatch в internal/service/decompose.go
priority: 40
parent: TSK-01MAP1QS9E6TB2C3FWA4FKEVEN
result: |-
    Выполнено коммитом e5bcb75.

    ## Что сделано

    stageSubtaskBatch (internal/service/decompose.go) разбит на именованные фазы с точным сохранением поведения:
    - `matchBatchDedupMarkers` — разметка no-op драфтов по маркеру среди существующих детей + ошибка неоднозначности маркера;
    - `buildBatchEntities` — материализация новых сабтасок (нормализация описания, суффикс-маркер, приоритет из драфта или конфига default_priority.subtask);
    - `wireBatchDependencies` — связи внутри батча по индексам драфтов (пропуск no-op/внешних целей) и валидация сущностей;
    - `persistBatchEntities` — атомарная запись файлов, накопление changeset, обновление project/Versions/index.

    Основная функция читается как последовательность этапов: гарды (parent/expected-version/availability) → дедуп → валидация драфтов (существующая validateSubtaskBatch) → построение → связи → персист созданных → завершение источника с каскадной синхронизацией → persistChangedEntities. Порядок операций, обёртки ошибок (WithEntityID), reloadLocked при сбоях записи и состав ChangeSet не изменены.

    ## Проверки

    gofmt, go vet ./..., go build, go test ./... (все пакеты, включая service и mcpserver) — зелёно. Чистый рефакторинг, поведение не менялось.
created_at: 2026-12-25T09:00:46.615881196Z
updated_at: 2026-12-26T12:33:28.299882282Z
completed_at: 2026-12-26T12:33:28.299882282Z
reopened_at: null
deleted_at: null
---

## Что сделать

Разбить stageSubtaskBatch (140 строк, internal/service/decompose.go:131) на осмысленные подфункции с сохранением точного поведения.

## Проверки

gofmt, go test ./..., go vet ./..., go build .
