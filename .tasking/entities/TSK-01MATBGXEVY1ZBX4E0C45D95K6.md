---
schema: 1
id: TSK-01MATBGXEVY1ZBX4E0C45D95K6
kind: task
title: 'Диагностика загрузки слоёв: ошибки с позицией и fallback'
priority: 30
parent: STO-01MAPSTXQB523FQ8PNHXSFWP0A
depends_on:
    - TSK-01MATBGJK0CD8SE87Y1R6DCPC9
result: 'Диагностика загрузки слоёв реализована в internal/logic (коммит 28c45c9): LoadIssue{Layer, File, Position, Message} с форматированием String; LoadWithDiagnostics(options) (*Engine, []LoadIssue) — нефатальная загрузка: нечитаемый каталог слоя даёт issue и не отменяет остальные слои, битый файл пропускается, определения нижележащих слоёв продолжают работать (подтверждено fallback-тестом на logicClamp), runtime-позиция из Error.Position, синтаксические ошибки несут строку в сообщении. LoadSources/LoadEngine сохраняют строгое поведение. Тесты: skip битого файла, fallback на нижний слой, сбор всех битых файлов в порядке загрузки, нечитаемая директория, чистые слои, String(). Задача стала завершаемой после исправления дочернего бага BUG-01MATCHGM0DDY9N12TC2K7E9R6 (автокоммит/Reindex, 28aa4ae). Проверки: gofmt, go test ./..., go vet ./..., go build ., CGO_ENABLED=0 — все пройдены. Коммиты: 28c45c9 (логика), 28aa4ae (блокирующий баг).'
created_at: 2026-12-26T23:38:37.403918298Z
updated_at: 2026-12-27T00:14:23.057549753Z
completed_at: 2026-12-27T00:14:04.702893015Z
reopened_at: null
deleted_at: null
---

## Что сделать

Диагностика загрузки слоёв логики: ошибки с файлом, позицией и причиной. Некорректный верхний слой не ломает запуск — действует предыдущий слой, но ошибка не маскируется молча и видна в диагностике. Тесты: fallback на предыдущий слой, восстановление после некорректных файлов, детализация ошибок.

## Проверки

gofmt, go test ./..., go vet ./..., go build .
