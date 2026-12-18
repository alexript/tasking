---
schema: 1
id: BUG-01MA58WWF702VW7KJSX654XA68
kind: bug
title: 'Windows: тест изоляции Git-подписи не переопределяет USERPROFILE'
priority: 0
parent: TSK-01MA58WSR735ZXMC5GBBGMTCJ7
result: Тестовая изоляция домашнего каталога учитывает Windows `USERPROFILE`; отсутствие подписи корректно приводит к `ErrAuthorNotConfigured` и pending journal entry.
created_at: 2026-12-18T19:08:40.8075622Z
updated_at: 2026-12-18T19:08:44.4319196Z
completed_at: 2026-12-18T19:08:44.4319196Z
deleted_at: null
---

## Проблема
`isolateGitConfig` изменял только `HOME` и `XDG_CONFIG_HOME`. На Windows `os.UserHomeDir` и go-git используют `USERPROFILE`, поэтому тест продолжал читать реальную пользовательскую Git-конфигурацию. `TestMissingAuthorConfigReturnsTypedPendingError` получал действительные имя и email пользователя и не возвращал ожидаемый `ErrAuthorNotConfigured`.

## Исправление
В `internal/gitcommit/signature_test.go` helper изоляции дополнительно устанавливает `USERPROFILE` во временный каталог теста. Теперь локальная, глобальная и системная цепочка подписи не получает авторские данные из реального профиля.

## Проверка
`TestMissingAuthorConfigReturnsTypedPendingError` возвращает typed error, HEAD остаётся неизменным, а запись журнала получает статус pending. Остальные signature-тесты также проходят.
