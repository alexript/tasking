---
schema: 1
id: BUG-01MATCDAWVEV4HZTNZG3663E1C
kind: bug
title: 'Автокоммит ломается после внешнего git gc: stale packfile-кэш go-git, нет Reindex, сбой не пишется в git-journal'
priority: 50
parent: TSK-01MATBGXEVY1ZBX4E0C45D95K6
created_at: 2026-12-26T23:54:08.667972516Z
updated_at: 2026-12-26T23:57:49.406518505Z
completed_at: null
reopened_at: null
deleted_at: 2026-12-26T23:57:49.406518505Z
---

## Что случилось

При завершении задачи TSK-01MATBGJK0CD8SE87Y1R6DCPC9 через MCP tasking_complete (2026-12-27, ~02:45 MSK) автокоммит сущности сорвался: «git_commit_failed: git tree verification failed: read subtree .agents: object not found». Сущность записана и помечена done, но её Markdown-файл остался некоммиченным; зафиксирован вручную (78eb9d2). Ошибка стабильно воспроизвелась при последующих попытках создать баг через MCP.

## Установленная причина

Внешний `git commit` (git CLI) во время коммита dbd60fa запустил `git gc --auto`: создан pack-8c7c7d065addf313de3f8ddb9a224681eb63c420 (02:42–02:45), все loose-объекты запакованы и удалены. Долгоживущий MCP-сервер держит открытый go-git v5.18.0 filesystem storer; его кэш packfiles сформирован при старте и не видит новый пак (в storage/filesystem/object.go есть Reindex(), но tasking его не вызывает). Чтение поддерева .agents из base tree падает с object not found. `git fsck` — чисто, объектное хранилище цело. Следующий автокоммит после gc невозможен до перезапуска сервера.

## Вторичный дефект

Сбой НЕ попал в git-journal: каталог .../git-journal в XDG state отсутствует, хотя по контракту плана ошибка подготовки/выполнения коммита сохраняется pending-записью и ретраится при следующей записи. Ручной коммит стал единственным обходом.

## Временный обходной путь (применён)

`git config gc.auto 0` + `git unpack-objects -r` нового пака в loose-объекты — сервер читает loose с диска при каждом обращении, цикл MCP разблокирован.

## Требуемое поведение (код)

- Перед коммитом (и/или при object-not-found при чтении деревьев) вызывать Reindex() go-git storer и повторять; воспроизвести в тесте: внешний git CLI commit с gc.auto + последующая мутация через долгоживущий сервис с авто-коммитом.
- Сбой tree verification должен сохраняться в git-journal как pending и успешно ретраиться; ручной коммит не требуется.
- Диагностика (doctor/TUI) показывает активные pending-записи.

## Проверки

Новые тесты gitcommit/service на сценарии выше; gofmt, go test ./..., go vet ./..., go build .
