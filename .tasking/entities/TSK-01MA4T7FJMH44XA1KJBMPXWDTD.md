---
schema: 1
id: TSK-01MA4T7FJMH44XA1KJBMPXWDTD
kind: task
title: Index-safe формирование коммита go-git
priority: 0
parent: STO-01MA4T5D5RK04NT5KRHFPA82QJ
result: 'Index-safe алгоритм go-git доведён до явной проверки результата: коммит строится только low-level blob/tree/commit objects от HEAD tree с наложением ChangeSet, без чтения/записи пользовательского index или checkout worktree. Перед ref update `verifyChanges` рекурсивно сравнивает flattened base/result tree entries: любые добавления, изменения modes/hash или удаления вне явных ChangeSet paths возвращают `ErrTreeVerification`; каждый заявленный файл отдельно сверяется по bytes/mode, а removed path должен отсутствовать. Удаление пустых каталогов происходит только вследствие явных removed files. Регрессионный тест на реальном репозитории теперь одновременно проверяет сохранение уже committed пользовательского файла и его исходного содержимого в HEAD tree, незахваченные staged/unstaged/untracked файлы, byte-identical `.git/index`, неизменный worktree, явное удаление только ChangeSet path, parents и идемпотентность. Пройдены `go test ./...`, `go test -race ./...`, `go vet ./...`, `go build .`; общее покрытие 84.4%, `internal/gitcommit` 78.5%.'
created_at: 2026-12-18T14:52:19.412698216Z
updated_at: 2026-12-18T17:01:37.413684271Z
completed_at: 2026-12-18T17:01:37.413684271Z
deleted_at: null
---

Реализовать коммит через изолированный index или low-level objects: взять HEAD tree, наложить только ChangeSet paths/bytes/modes, создать tree/commit и обновить ref без изменения пользовательского index/worktree. Проверять итоговый tree и отсутствие staged чужих путей; удалённые файлы допускаются только из явного ChangeSet, untracked/modified вне списка не затрагиваются.
