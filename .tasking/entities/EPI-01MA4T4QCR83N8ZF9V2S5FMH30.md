---
schema: 1
id: EPI-01MA4T4QCR83N8ZF9V2S5FMH30
kind: epic
title: Автоматические Git-коммиты ресурсов Tasking через go-git
priority: 10
result: 'Эпик завершён 2026-12-19. Реализация: low-level tree/commit от HEAD без захвата пользовательского index, WorktreeCommitter с index.lock + repository flock + commondir-aware открытием, CAS ref update, pending journal с dedup, шаблоны сообщений со слоями конфигурации. Проверки: failure/recovery/race-тесты, матрица временных репозиториев (unborn/ветка/detached/nested/.git-file/linked/batch/no-git, коммит e68a0e2), документация PLAN/README, фикс CI без git identity, атомарность .git/index между процессами (907eed4). Windows-валидация junction исключена по решению пользователя и перенесена в EPI-01MA4WKZ64VJNW3MBT26Z2WXC6: TSK-01MA6Q19TVAFTS586HA7JHK151 + BUG-01MA59D35NSPG6QH3APCWXHGFK.'
created_at: 2026-12-18T14:50:49.112445037Z
updated_at: 2026-12-19T08:36:06.433796158Z
completed_at: 2026-12-19T08:35:33.829089608Z
reopened_at: null
deleted_at: null
---

Интегрировать `github.com/go-git/go-git` так, чтобы при работе проекта внутри Git worktree каждая успешная операция изменения ресурсов Tasking автоматически фиксировалась отдельным осмысленным коммитом.

## Основное поведение

- `git.auto_commit.enabled=true` по умолчанию; при отсутствии Git worktree интеграция является no-op, а явное отключение прекращает создание новых коммитов.
- Один логический вызов service — один коммит: entity/document/config/UX-resource операции и batch-изменения не разбиваются на коммиты по файлам.
- В коммит попадают только точные пути и содержимое, записанные операцией Tasking: `.tasking` и управляемые UX-файлы, включая проектный UX-skill при его редактировании через Tasking.
- Никаких `git add -A`, reset, clean, stash, checkout, force-update или push. Внешние staged/unstaged изменения и позиция пользователя в worktree сохраняются.
- Реализация commit transaction не должна захватывать ранее staged пользовательские пути: использовать изолированный index либо low-level tree/commit objects go-git с явной проверкой эквивалентности итогового дерева.
- Запись ресурсов остаётся источником истины. Ошибка Git не скрывается: операция получает статус `commit_pending`, durable journal позволяет повторить коммит при следующей операции/запуске без дублирования и потери ресурсов.
- Read-only операции, XDG session state, UX runs и временные изолированные UX projects не создают коммитов в пользовательском репозитории.

## Шаблоны сообщений

Предусмотреть встроенные шаблоны для create/update/move/complete/reopen/delete/restore/dependencies, batch, documents, configuration и UX-ресурсов. Пользовательские шаблоны применяются в порядке defaults → system XDG → user XDG → project → CLI → session, поддерживают типизированные поля операции, entity, paths и batch summary, проверяются до сохранения и имеют preview. Секреты и токены не записываются в конфигурацию или сообщения.

## Критерий готовности эпика

На временных Git-репозиториях реальные операции Tasking создают воспроизводимые коммиты с ожидаемыми сообщениями и точным набором файлов, включая initial/detached HEAD и batch. Пользовательские изменения и index сохраняются, конфликт HEAD не перезаписывается, ошибки восстанавливаются через pending journal. Стандартные test/race/vet/build/coverage проходят, README.md и PLAN.md описывают конфигурацию и границы поведения.
