---
schema: 1
id: BUG-01MAYMKX1B3WH3N8BHWXCG9Q8N
kind: bug
title: Прогоны тестов перезаписывают theme в реальном пользовательском конфиге на light
priority: 200
parent: TSK-01MA0K1A4W4DZPCJ6ZJ590BMVG
result: |-
    Исправлено в коммите 0ba0202 (план обновлён серверным коммитом 91dec1a). Прежнее описание NO_COLOR-рендера в result относилось к другому дефекту (коммит 1bef3c3); здесь закрыта именно перезапись файла пользовательского конфига из тестов.

    Что сделано:
    1. Изоляция в `newTestService` (internal/service/service_test.go): вызывает новый общий помощник `testutil.IsolateConfigEnvironment(t)`, который перенаправляет `HOME`, `USERPROFILE`, `XDG_CONFIG_HOME`, `XDG_CONFIG_DIRS` и `XDG_STATE_HOME` во временные каталоги (не трогая locale и без изменения поведения продукта). `TestProjectConfigCommitKeysResetAndDisable` и все остальные тесты `internal/service` через `newTestService` теперь пишут `ScopeUser` только во временный каталог.
    2. Общий помощник `testutil.IsolateConfigEnvironment` вынесен в `internal/testutil/environment.go`; `IsolateCLIEnvironment` переиспользует его и добавляет закрепление локали, как раньше. `preserveGoCaches` кэширует значения `go env GOCACHE/GOMODCACHE` через `sync.Once` на процесс тестов (не плодит сотни `go env` подпроцессов при вызове из каждого `newTestService`), сохраняя кэши при смене `HOME`.
    3. Регрессионный барьер от всего класса ошибок (`internal/config/user_write_guard.go` + вызов в `config.SaveResource` ветке `ScopeUser`, через который идут `config.Save` и `Service.SaveConfiguration`):
       - Пути реального пользовательского конфига (`initialUserConfigDir` и `<initialHomeDir>/.config`) фиксируются при инициализации пакета `config` — до того как любой тест вызовет `t.Setenv`.
       - В тестовом процессе (`os.Args[0]` оканчивается на `.test` с учётом `.exe`) любая запись `ScopeUser` внутрь этих реальных каталогов отклоняется ДО чтения/записи/создания каталогов с явной ошибкой `refusing to write real user configuration ... isolate XDG_CONFIG_HOME and HOME (use testutil.IsolateConfigEnvironment)` — тест падает на `t.Fatal(err)` вместо тихого повреждения данных. В обычном бинарнике `tasking` (`isTestProcess() == false`) guard никогда не срабатывает, поведение продукта не изменено.
    4. Операторская тема `theme: catppuccin-macchiato` в `~/.config/tasking/config.yaml` восстановлена (тесты за время сессии успели перезаписать её обратно на `light` до фикса). После восстановления полные прогоны `go test ./... -count=1`, `go test -race ./... -count=1` и coverage запускались с контролем sha256 файла `~/.config/tasking/config.yaml`: контрольная сумма осталась неизменной (`sha256sum -c: OK`) во всех прогонах — файл больше не перезаписывается тестами.
    5. Документация: `docs/development.md` и продуктовый план `DOC-01MAC8TJ9VF5KXW9BJE899823Z` фиксируют обязательность `IsolateConfigEnvironment`/`IsolateCLIEnvironment` и наличие guard.

    Новые тесты:
    - `internal/config/user_write_guard_test.go`: `isTestProcess()` истинно под `go test`; guard блокирует реальные пути и пропускает временные; `Save(ScopeUser, ...)` при `XDG_CONFIG_HOME = initialUserConfigDir` возвращает ошибку отказа и оставляет реальный файл побайтово неизменным, а в изолированном `XDG_CONFIG_HOME` пишет штатно.
    - `internal/service/test_env_isolation_test.go` (`TestNewTestServiceIsolatesUserConfigWrites`): `newTestService` меняет `XDG_CONFIG_HOME` на изолированный, а `SaveConfiguration(ScopeUser, {"theme": "light"})` (ровно вызов из `TestProjectConfigCommitKeysResetAndDisable`) пишет внутрь изолированного каталога и не меняет реальный файл.
    - `internal/testutil/environment_test.go`: проверяет перенаправление `HOME`/`USERPROFILE`/XDG переменных и сохранение `GOCACHE`/`GOMODCACHE`.

    Проверки: gofmt, go vet ./..., go test ./... -count=1, go test -race ./... -count=1 (rc=0, без DATA RACE), go build . и coverage (86.2%, порог 60%) прошли; `tasking_validate` valid=true. Дерево git чистое.
created_at: 2026-12-28T15:34:30.187663983Z
updated_at: 2026-12-30T22:06:59.745329493Z
completed_at: 2026-12-30T22:06:50.731941114Z
reopened_at: 2026-12-29T10:25:15.011016145Z
deleted_at: null
---

## Наблюдаемое поведение (оператор)

- 2026-12-28: после пересборки tasking тема оформления «сбрасывается» в Light.
- 2026-12-29 (переоткрытие): в `~/.config/tasking/config.yaml` само по себе оказывается значение `theme: light` — перезаписано значение В ФАЙЛЕ, а не только рендер. Ожидание оператора: значение темы в конфиге меняется только при изменении темы через форму настроек с последующим сохранением и никогда — само по себе (пересборка, прогоны тестов, запуск в виртуальном терминале, NO_COLOR и т.п.).

## Причина (установлена 2026-12-29 при переоткрытии)

`TestProjectConfigCommitKeysResetAndDisable` (internal/service/document_config_commit_test.go:74, строка существует с коммита 9aab9f9 от 2026-12-18) вызывает:

    service.SaveConfiguration(ctx, config.ScopeUser, map[string]any{"theme": "light"})

Помощник `newTestService` (internal/service/service_test.go:521) НЕ изолирует окружение (нет `t.Setenv` для XDG_CONFIG_HOME/HOME), поэтому `config.Save(ScopeUser, …)` пишет в РЕАЛЬНЫЙ `~/.config/tasking/config.yaml`. Каждый прогон `go test ./...` (или `./internal/service`) молча перезаписывает тему оператора на `light`. Пересборка бинарника случайна: оператор обычно пересобирает и запускает тесты вместе — отсюда впечатление «сброс после пересборки».

Доказательства:

- mtime `~/.config/tasking/config.yaml` = 2026-12-29 11:29:30 — точно в окне прогона `go test ./...` после коммита 1bef3c3 (11:22); в XDG state в это же окно попадают свежие артефакты тестовых UX-реплеев (RPT-* 11:20–11:33).
- Текущее содержимое конфига: настройки оператора (locale ru-RU, nerdfont, agents) сохранены, изменён только `theme: light` — характер следа merge-patch записи `config.Save`.
- Точное совпадение значения: тест сохраняет ровно `{"theme": "light"}`.
- Ревизия 2026-12-29 всех вызовов `config.Save`/`SaveConfiguration(ScopeUser)` в тестах: internal/config (setConfigEnvironment), internal/storage/stage1_test, internal/tui (newTestApp изолирует XDG_CONFIG_HOME), internal/cli (isolateCLIConfig), internal/acpclient/process_test — изолированы; НЕ изолирован только document_config_commit_test.go:74.

Вывод предыдущего расследования (result ниже) о «NO_COLOR-рендере без потери значения» описывает реальный, но ДРУГОЙ эффект (диагностика недоступных цветов, коммит 1bef3c3), а перезапись значения в файле не объясняла: в 2026-12-28 пути записи в internal/service не проверялись, и на момент проверки конфиг ещё содержал catppuccin-macchiato.

## Что сделать

1. Изолировать окружение в `newTestService` (или в самом тесте): `t.Setenv` XDG_CONFIG_HOME/XDG_CONFIG_DIRS/HOME во временные каталоги (по образу testutil.IsolateCLIEnvironment / newTestApp). Исправление касается только тестовой инфраструктуры, поведение продукта не меняется.
2. Регрессионная защита от повторения класса: в testutil добавить помощник изоляции конфигурации и использовать его во всех тестах, пишущих конфиг; рассмотреть guard, падающий при записи в реальный пользовательский конфиг из-под тестов.
3. Восстановить `theme: catppuccin-macchiato` в реальном конфиге оператора (выполнено при переоткрытии 2026-12-29).
4. Стандартные проверки: gofmt, go test ./..., go test -race ./..., go vet ./..., go build ., coverage ≥ 60%.

## Не является причиной (зафиксировано для полноты)

- selectTheme/newSettingsScreen: если настроенная тема отсутствует в реестре, дропдаун молча остаётся на первой теме — отдельный косметический дефект отображения; к перезаписи конфига не приводит (changedValues не пропускает неизменённые значения).
- NO_COLOR/терминал без цветов: монохромный рендер + предупреждение при старте (1bef3c3) — сохраняется как отдельная диагностика, к значению в файле отношения не имеет.

## Влияние

Высокое: каждый прогон тестов молча портит реальные пользовательские данные вне репозитория (пользовательский конфиг); продукт выглядит «сбрасывающим тему после пересборки», что подрывает доверие к предсказуемости конфигурации.
