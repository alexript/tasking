---
schema: 1
id: SUB-01MAP6WXMNRAXP97BBPRM1BBR7
kind: subtask
title: Декомпозиция worktree_index.go и writeTree в internal/gitcommit
priority: 150
parent: TSK-01MAP1QS9E6TB2C3FWA4FKEVEN
result: 'Два файла — два коммита. worktree_index.go: synchronizeCommittedIndexAttempt разбит на loadIndexSyncState (структура indexSyncState: путь, индекс, CAS-версия, дерево коммита), applyCommittedIndexChanges + updateIndexEntry (обновление стат-данных записи индекса из файла ворк-тира), writeCommittedIndex (сортировка, сброс кэш-расширений, атомарная CAS-запись). committer.go: writeTree разбит на baseTreeEntries, splitTreeChanges (прямые vs вложенные по первому сегменту пути), applyDirectTreeChanges, applyNestedTreeChanges (рекурсия, удаление пустых директорий), storeTreeEntries (детерминированная сортировка, zero hash для пустого дерева). Поведение и порядок обхода сохранены. Проверки: gofmt, go test ./... (включая gitcommit), go vet ./..., go build . — все пройдены. Коммиты: 7a19255, 27a5eee.'
created_at: 2026-12-25T09:00:50.197451559Z
updated_at: 2026-12-26T22:27:58.080289053Z
completed_at: 2026-12-26T22:27:58.080289053Z
reopened_at: null
deleted_at: null
---

## Что сделать

Разбить synchronizeCommittedIndexAttempt (92 строки, internal/gitcommit/worktree_index.go:86) и writeTree (82 строки, committer.go:212) на осмысленные подфункции с сохранением точного поведения. Один файл — один коммит.

## Проверки

gofmt, go test ./..., go vet ./..., go build .; gitcommit-тесты проходят.
