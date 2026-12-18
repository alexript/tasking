---
schema: 1
id: BUG-01MA5DM659P06BGZWWTWJ51064
kind: bug
title: CLI-тесты зависят от locale в реальном пользовательском XDG config
priority: 5
parent: TSK-01MA4T9Y14GWYF9YPVZ58WQ1FD
result: 'Добавлен общий `testutil.IsolateCLIEnvironment`: временные HOME/USERPROFILE и XDG config/state/system, английская shell locale, установка и восстановление глобальной l10n locale. Helper сохраняет исходные GOCACHE/GOMODCACHE для дочерних `go run`/`go build`, чтобы временный HOME не вызывал загрузки модулей и ошибки cleanup. Все CLI main/locale/release тесты используют изоляцию; прежний `isolateCLIConfig` делегирует общему helper. `TestRunVersion` и `TestRootVersionCommand` создают ambient XDG config с `locale: ru-RU` и проверяют английский output после изоляции. Исправление зафиксировано коммитом `e8becbf` (`test: isolate CLI environment`). В реальном пользовательском окружении с ru-RU прошли `go test . ./internal/cli -count=1`, полные `go test ./...` и `go test -race ./...`; также прошли `go vet ./...` и `go build .`.'
created_at: 2026-12-18T20:31:18.697378624Z
updated_at: 2026-12-18T22:57:53.391807818Z
completed_at: 2026-12-18T22:57:53.391807818Z
reopened_at: null
deleted_at: null
---

## Наблюдаемое поведение
При валидном пользовательском `~/.config/tasking/config.yaml` с `locale: ru-RU` стандартный `go test ./...` падает без изменений исходного кода:
- `TestRunVersion` и `TestRootBuildVersionInjection` получают `tasking dev (схема хранилища 1)` вместо английского текста;
- `TestHelpPrintsUsageAndSucceeds` получает `Использование:` вместо `Usage:`;
- аналогично `TestRootVersionCommand` ожидает фиксированный английский output.

Shell locale при этом `en_US.UTF-8`; источник подтверждён чтением пользовательского XDG config. С пустым временным `XDG_CONFIG_HOME`/`XDG_CONFIG_DIRS` тесты должны изолироваться от машины разработчика.

## Ожидаемое поведение
Тесты CLI, проверяющие built-in английские сообщения, сами устанавливают изолированные XDG/HOME окружения и явную локаль. Запуск стандартного набора не зависит от реальной пользовательской темы, locale, ключей или других настроек. Отдельные locale-тесты продолжают проверять явный `ru-RU` и fallback без утечки глобального состояния.

## Влияние
Локальная настройка пользователя делает обязательный validation workflow красным и маскирует результат независимых изменений. Для прогона приходится внешне переопределять XDG environment.

## Исправление и проверки
Найти все CLI/root tests, вызывающие `run`, `execute` или `go run .` без изоляции. Добавить общий helper для временных `HOME`, `USERPROFILE`, `XDG_CONFIG_HOME`, `XDG_CONFIG_DIRS`, `XDG_STATE_HOME` и восстановления `l10n` состояния; использовать его в affected tests. Добавить regression fixture с `locale: ru-RU` во внешнем config и проверить, что тестовый harness его не читает. Прогнать `go test ./...` и `go test -race ./...` с разными реальными пользовательскими locale.
