---
schema: 1
id: TSK-01MATBG5FPGK5NM63VWYVHQ3WA
kind: task
title: Базовые lisp-исходники и go:embed в бинарь
priority: 10
parent: STO-01MAPSTXQB523FQ8PNHXSFWP0A
result: 'Базовые lisp-исходники созданы: internal/logic/builtin/base.lisp (стартовые определения logicMin/logicMax/logicClamp в диалекте zygomys, комментарии //) внедрены в бинарь через go:embed по образцу internal/l10n (//go:embed builtin/*.lisp, embed.FS). internal/logic/sources.go экспортирует Source{Name, Content} и BuiltinSources() с детерминированной сортировкой по имени. Тесты sources_test.go: непустота и порядок сортировки, детерминизм между вызовами, загрузка всех встроенных источников через Engine (base.lisp парсится и logicClamp работает). Проверки: gofmt, go test ./... (включая internal/logic), go vet ./..., go build ., сборка CGO_ENABLED=0 — статический бинарь с встроенными исходниками — все пройдены. Коммит: add9bb6.'
created_at: 2026-12-26T23:38:12.854139192Z
updated_at: 2026-12-26T23:42:20.039436606Z
completed_at: 2026-12-26T23:42:20.039436606Z
reopened_at: null
deleted_at: null
---

## Что сделать

Базовые lisp-исходники бизнес-логики в репозитории Tasking: папка с .lisp-файлами и детерминированный go:embed по образцу internal/l10n/l10n.go (//go:embed ...), содержимое попадает в итоговый бинарь. Стартовый набор базовых определений.

## Проверки

gofmt, go test ./..., go vet ./..., go build .; embed работает (файлы доступны из бинаря, тест читает встроенный источник).
