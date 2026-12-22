---
schema: 1
id: BUG-01MAC8ZZJXGYG1EQRP7NSAMQNN
kind: bug
title: tasking init --root требует существующий каталог
priority: 9223372036854775807
parent: TSK-01MAC8ZTTG46TEWE0BD5W3SWMH
result: |-
    Исправлено (коммит 4f097bc): init --root создаёт недостающие каталоги.

    ## Что сделано
    - internal/storage/init.go: storage.Initialize сначала filepath.Abs + os.MkdirAll корня проекта (0o755), затем cleanDirectory; ошибка создания каталога (например, путь — файл) даёт «create project directory %q: …» без рекомендаций в цикл.
    - internal/cli/main.go: для команды init провал resolveRoot больше не даёт «run 'tasking init' in a project directory»: с явным --root используется сам путь (инициализация создаст его), без --root — fallback на текущий рабочий каталог вместо циклического совета; для остальных команд (tui/mcp/doctor) поведение без изменений.
    - README.md: описание init дополнено (создание отсутствующего --root, fallback на CWD).

    ## Тесты (internal/cli/main_test.go)
    - TestInitCreatesMissingRootDirectory: init --root в несуществующий вложенный каталог создаёт его и .tasking/config.yaml, вывод «Initialized…».
    - TestInitWithoutRootFallsBackToWorkingDirectory: init без --root в свежем каталоге (не проект) инициализирует CWD вместо ошибки ErrRootNotFound.
    - TestInitRootPointingAtFileFailsWithoutLoop: init --root на путь-файл падает и сообщение не содержит «tasking init» (нет цикла).
    - Существующие тесты init (повторный init не портит конфиг, TestFlagsAfterCommand) проходят.

    ## Проверки
    - gofmt, go test ./..., go test -race (service/cli/storage/mcpserver), go vet, go build, coverage 84.0% (check-coverage OK).
created_at: 2026-12-21T12:25:03.325638028Z
updated_at: 2026-12-22T11:42:00.82318696Z
completed_at: 2026-12-22T11:42:00.82318696Z
reopened_at: null
deleted_at: null
---

## Наблюдаемое поведение
`tasking init --root /tmp/new/project` завершается ошибкой `inspect path "/tmp/new/project": stat ...: no such file or directory; run 'tasking init' in a project directory`, если целевой каталог ещё не создан. Для bootstrap-команды это неожиданно: пользователь как раз хочет, чтобы каталог создался; сообщение советует выполнить ту же команду, которая только что не сработала.

## Ожидаемое поведение
`tasking init --root <путь>` создаёт недостающие каталоги (как `os.MkdirAll`) и инициализирует `.tasking`, либо явно сообщает, что нужно предварительно создать каталог, без рекомендаций, ведущих в цикл.

## Проверка
Тест CLI: init --root в несуществующий каталог создаёт его и хранилище; init --root в существующий проект не портит данные; сообщение об ошибке для невалидного пути не вводит в цикл.
