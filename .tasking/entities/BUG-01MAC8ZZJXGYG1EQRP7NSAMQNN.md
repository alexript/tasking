---
schema: 1
id: BUG-01MAC8ZZJXGYG1EQRP7NSAMQNN
kind: bug
title: tasking init --root требует существующий каталог
priority: 9223372036854775807
parent: TSK-01MAC8ZTTG46TEWE0BD5W3SWMH
created_at: 2026-12-21T12:25:03.325638028Z
updated_at: 2026-12-21T12:25:03.325638028Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Наблюдаемое поведение
`tasking init --root /tmp/new/project` завершается ошибкой `inspect path "/tmp/new/project": stat ...: no such file or directory; run 'tasking init' in a project directory`, если целевой каталог ещё не создан. Для bootstrap-команды это неожиданно: пользователь как раз хочет, чтобы каталог создался; сообщение советует выполнить ту же команду, которая только что не сработала.

## Ожидаемое поведение
`tasking init --root <путь>` создаёт недостающие каталоги (как `os.MkdirAll`) и инициализирует `.tasking`, либо явно сообщает, что нужно предварительно создать каталог, без рекомендаций, ведущих в цикл.

## Проверка
Тест CLI: init --root в несуществующий каталог создаёт его и хранилище; init --root в существующий проект не портит данные; сообщение об ошибке для невалидного пути не вводит в цикл.
