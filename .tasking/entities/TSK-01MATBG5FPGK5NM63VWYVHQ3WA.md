---
schema: 1
id: TSK-01MATBG5FPGK5NM63VWYVHQ3WA
kind: task
title: Базовые lisp-исходники и go:embed в бинарь
priority: 10
parent: STO-01MAPSTXQB523FQ8PNHXSFWP0A
created_at: 2026-12-26T23:38:12.854139192Z
updated_at: 2026-12-26T23:38:12.854139192Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Что сделать

Базовые lisp-исходники бизнес-логики в репозитории Tasking: папка с .lisp-файлами и детерминированный go:embed по образцу internal/l10n/l10n.go (//go:embed ...), содержимое попадает в итоговый бинарь. Стартовый набор базовых определений.

## Проверки

gofmt, go test ./..., go vet ./..., go build .; embed работает (файлы доступны из бинаря, тест читает встроенный источник).
