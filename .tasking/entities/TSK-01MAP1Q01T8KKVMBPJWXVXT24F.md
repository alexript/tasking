---
schema: 1
id: TSK-01MAP1Q01T8KKVMBPJWXVXT24F
kind: task
title: Устранить дублирование атомарной записи localetl vs storage
priority: 40
parent: STO-01MAP1NXQ3YVSV1KVXAYP9CGHN
created_at: 2026-12-25T07:30:13.178181596Z
updated_at: 2026-12-25T07:30:13.178181596Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Проблема

internal/localetl/store.go Store.Save дублирует реализацию атомарной записи из internal/storage/atomic.go: временный файл + Chmod + Write + Sync + Close + rename с retry на Windows + fsync родительской директории (см. localetl/store.go:63-110 и storage/atomic.go:85-152). Логика атомарности живёт в двух местах и может разойтись.

## Что сделать

- Перевести localetl.Store.Save на storage.WriteFileAtomic (или общий внутренний helper), если это не создаёт нежелательных зависимостей cmd/localetl; при необходимости вынести общую функцию в минимальный пакет.
- Сохранить особенности localetl: права файла, absence of version conflict.
- Убедиться, что тесты localetl (перезапись, permissions, concurrency) проходят.

## Проверки

gofmt, go test ./... ./cmd/... , go vet ./..., go build .
