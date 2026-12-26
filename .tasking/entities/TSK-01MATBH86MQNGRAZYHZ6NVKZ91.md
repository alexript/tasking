---
schema: 1
id: TSK-01MATBH86MQNGRAZYHZ6NVKZ91
kind: task
title: Повторная загрузка слоёв логики по требованию (reload)
priority: 40
parent: STO-01MAPSTXQB523FQ8PNHXSFWP0A
created_at: 2026-12-26T23:38:48.404864275Z
updated_at: 2026-12-26T23:38:48.404864275Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Что сделать

Повторная загрузка исходников логики по требованию без перезапуска процесса: перечитывает все три слоя (embed + personal + project), применяет те же правила слияния и диагностики. Для редактора и подхвата внешних изменений.

## Проверки

gofmt, go test ./... (reload меняет поведение после правки файлов слоя), go vet ./..., go build .
