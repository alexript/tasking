---
schema: 1
id: TSK-01MATBGJK0CD8SE87Y1R6DCPC9
kind: task
title: Трёхслойная загрузка built-in < personal < project со слиянием
priority: 20
parent: STO-01MAPSTXQB523FQ8PNHXSFWP0A
depends_on:
    - TSK-01MATBG5FPGK5NM63VWYVHQ3WA
created_at: 2026-12-26T23:38:26.272823401Z
updated_at: 2026-12-26T23:39:00.820493991Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Что сделать

Трёхслойная загрузка исходников логики: built-in (embed) < personal (папка logic в пользовательском XDG config Tasking) < project (.tasking/logic, версионируется). Детерминированный порядок файлов (сортировка по имени), конфликты одинаковых имён определений разрешаются более высоким слоем. Правила слияния слоёв описаны и покрыты тестами.

## Проверки

gofmt, go test ./... (порядок загрузки, конфликты имён, приоритет слоёв), go vet ./..., go build .
