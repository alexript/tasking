---
schema: 1
id: TSK-01MATBGXEVY1ZBX4E0C45D95K6
kind: task
title: 'Диагностика загрузки слоёв: ошибки с позицией и fallback'
priority: 30
parent: STO-01MAPSTXQB523FQ8PNHXSFWP0A
depends_on:
    - TSK-01MATBGJK0CD8SE87Y1R6DCPC9
created_at: 2026-12-26T23:38:37.403918298Z
updated_at: 2026-12-27T00:14:04.702893015Z
completed_at: 2026-12-27T00:14:04.702893015Z
reopened_at: null
deleted_at: null
---

## Что сделать

Диагностика загрузки слоёв логики: ошибки с файлом, позицией и причиной. Некорректный верхний слой не ломает запуск — действует предыдущий слой, но ошибка не маскируется молча и видна в диагностике. Тесты: fallback на предыдущий слой, восстановление после некорректных файлов, детализация ошибок.

## Проверки

gofmt, go test ./..., go vet ./..., go build .
