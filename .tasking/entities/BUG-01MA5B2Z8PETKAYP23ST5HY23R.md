---
schema: 1
id: BUG-01MA5B2Z8PETKAYP23ST5HY23R
kind: bug
title: Out-of-order применение внешних событий при равных UpdatedAt
priority: 10
parent: TSK-01MA5B2RF2D702N2GMDX2BTHT6
result: 'Исправлено в коммите b9cd8c8: ApplyExternal разрешает события по digest файла (storage.Version), а не по UpdatedAt; при расхождении digest debounced-снимка с актуальным файлом содержимое перечитывается с диска, поэтому индекс и версии сводимы с диском независимо от порядка и дублирования событий. Removed-события применяются только к отслеживаемым сущностям и игнорируются, если файл на диске совпадает с отслеживаемой версией; TUI-индекс обновляется из сервиса. Регрессионные тесты: out-of-order события с равными UpdatedAt для entity и document, stale/duplicate removal (internal/service/external_test.go). race/test/vet/build проходят.'
created_at: 2026-12-18T19:46:57.430572064Z
updated_at: 2026-12-19T07:23:09.351354972Z
completed_at: 2026-12-19T07:23:09.351354972Z
reopened_at: null
deleted_at: null
---

`ApplyExternal` сравнивает внешние события только по `UpdatedAt` (internal/service/external.go:30): при совпадении меток времени возможно применение более старой версии поверх более новой; fsnotify не гарантирует порядок и доставку событий, поэтому индекс может разойтись с диском без признака ошибки. Исправление отслеживается задачей TSK-01MA5B2RF2D702N2GMDX2BTHT6.
