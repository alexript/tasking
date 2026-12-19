---
schema: 1
id: TSK-01MA4T9XZ1HH4H0XJY62V9B4KE
kind: task
title: Интеграционная матрица временных Git-репозиториев
priority: 0
parent: STO-01MA4T5DD5ZAPN7D1TF2X29DHP
result: 'Выполнено в коммите e68a0e2: добавлен консолидированный матричный тест TestWorktreeMatrixIntegrationScenarios (internal/gitcommit/worktree_matrix_test.go) на реальных временных go-git репозиториях без сетевых remote. Сценарии: unborn HEAD (parents==nil), обычная feature-ветка (HEAD symref не меняется, master ref не тронут), detached HEAD (обновляется только HEAD, branch refs нетронуты), вложенный project root (пути резолвятся в worktree-relative, пользовательский файл вне проекта сохранён), `.git`-файл репозиторий, реальный linked worktree через `git worktree add` (skip без git-бинарника; commit идёт в linked-ветку, main ref и index байт-в-байт не изменены), batch из create/modify/remove в одном коммите (result.Paths включает удаление, дерево отражает финальное состояние), typed ошибки no-git/bare. Каждый сценарий проверяет message, parents, точный набор committed path set, содержимое дерева и сохранность пользовательских staged/unstaged/untracked файлов; чтения выполняются через тот же commondir-aware openRepository, что использует коммитер. Windows-специфичная часть (junction) выделена в отдельную задачу TSK-01MA6Q19TVAFTS586HA7JHK151 с багом BUG-01MA59D35NSPG6QH3APCWXHGFK и будет выполнена на Windows-машине. Ранее в рамках стори уже закрыты failure/recovery/race-тесты (TSK-01MA4T9Y14GWYF9YPVZ58WQ1FD), документация (TSK-01MA4T9Y39Y33XY22DMP95ARTG), CI-фикс без git identity (TSK-01MA5K2AEDQYNZ92A5GR9XNNC6). go test ./..., -race ./internal/gitcommit, vet, build — зелёные.'
created_at: 2026-12-18T14:53:39.681191259Z
updated_at: 2026-12-19T08:35:15.997641197Z
completed_at: 2026-12-19T08:35:15.997641197Z
reopened_at: null
deleted_at: null
---

Создать tests на реальном go-git без сетевых remote: initial/unborn и обычная ветка, detached HEAD, вложенный project root, `.git` file/linked worktree и no-git no-op. Для каждого сценария проверять commit/tree/message/parents, сохранение staged/unstaged/untracked пользовательских файлов и точный набор resource paths, включая batch и ignored-path policy.
