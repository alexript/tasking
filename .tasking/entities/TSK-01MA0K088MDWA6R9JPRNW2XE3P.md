---
schema: 1
id: TSK-01MA0K088MDWA6R9JPRNW2XE3P
kind: task
title: Устранить дефекты MigrateFileAtomic
priority: 20
parent: STO-01MA0JRGQVQNH48FJ1YBSAMB46
created_at: 2026-12-16T23:29:04.7886913Z
updated_at: 2026-12-17T08:10:15.950099568Z
completed_at: 2026-12-17T08:10:15.950099568Z
deleted_at: null
---

internal/storage/migration.go:58-63 вызывает migrator.Migrate на nil *Migrator (паника), результат миграции не валидируется (не парсится, schema != to не проверяется) — битая миграция атомарно записывает непарсируемый файл. Migrate (migration.go:88-101) при from > to молча возвращает данные без ошибки (даунгрейд игнорируется). Код пока dormant (используется только тестами). Добавить nil-защиту, валидацию результата (парс + версия), явную ошибку или политику для даунгрейда; тесты на битый мигратор и даунгрейд.
