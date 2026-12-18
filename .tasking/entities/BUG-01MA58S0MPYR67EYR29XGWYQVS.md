---
schema: 1
id: BUG-01MA58S0MPYR67EYR29XGWYQVS
kind: bug
title: 'Windows: некорректный путь к глобальному .gitconfig в go-git'
priority: 0
parent: TSK-01MA58RZZGMHKBZSFXEQ52NVD1
result: 'Устранено формирование пути `\C:\...`: конфигурации и exclude-файлы читаются через корректные OS-пути. Связанные Git-, journal-, CLI- и release-тесты проходят.'
created_at: 2026-12-18T19:06:34.0063087Z
updated_at: 2026-12-18T19:06:34.6421835Z
completed_at: 2026-12-18T19:06:34.6421835Z
deleted_at: null
---

## Проблема
`repositoryPatterns` передавал в `gitignore.LoadGlobalPatterns` файловую систему `osfs`, укоренённую в `\`. На Windows абсолютный домашний путь объединялся с этим корнем и превращался в некорректный `\C:\Users\...\.gitconfig`. Из-за этого `DiscoverWorktree` завершался ошибкой загрузки global ignore rules.

Ошибка проявлялась в тестах вложенных проектов, `.git`-файла, linked worktree и ignore-политики, а также в `OpenService`. Journal retry не мог получить актуальный HEAD и возвращал `ErrHeadConflict`; release-тест завершался на MCP `initialize` с EOF.

## Исправление
В `internal/gitcommit/worktree.go` загрузка системных и глобальных ignore-правил выполняется через обычные OS-пути и `os.ReadFile`. Git-конфигурация разбирается декодером go-git, значение `core.excludesfile` поддерживает абсолютные, относительные и `~`-пути. Репозиторный `info/exclude` подключается по-прежнему.

## Проверка
Проходят тесты `TestDiscoverWorktree*`, `TestResourcePathIgnorePolicy`, `TestOpenServiceCreatesRealCommitForNestedProject`, journal retry и запуск MCP в release-сценарии.
