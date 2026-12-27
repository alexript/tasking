---
schema: 1
id: TSK-01MAVE0W6STENH4A6NAPTR2N5M
kind: task
title: Атомарное сохранение и валидация парсером
priority: 30
parent: STO-01MAPSTYRKVSRMXAZDF8VX5GG0
depends_on:
    - TSK-01MAVE0VSJ1ZRF64HJWN56Y21N
result: 'Зафиксировано решение: сохранение при parse/load ошибке блокируется. ValidateLogicContent проверяет ещё несохранённый текст в изолированном интерпретаторе с configured limits; SaveLogicSource и CreateLogicSource вызывают её до WriteFileAtomic и возвращают LogicValidationError со слоем, файлом, позицией и причиной. Version conflict сохраняет приоритет над валидацией stale-содержимого; dirty-буфер и файл не изменяются при отказе. Обновлены сервисные/TUI-тесты и docs; прежний diagnostics-тест переведён на внешнюю ошибку + исправление сохранением. Коммит d160abd (`feat(service): validate logic before saving`). Полные go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84.6%.'
created_at: 2026-12-27T09:41:31.993173673Z
updated_at: 2026-12-27T21:53:10.798039339Z
completed_at: 2026-12-27T21:53:10.798039339Z
reopened_at: null
deleted_at: null
---

Атомарное сохранение (temp+rename+fsync по образцу internal/storage/atomic.go). Валидация перед сохранением парсером выбранного интерпретатора с диагностикой (файл, позиция, причина). Зафиксировать решение: блокировать сохранение при ошибке парсинга или сохранять с явным подтверждением. Часть истории STO-01MAPSTYRKVSRMXAZDF8VX5GG0.
