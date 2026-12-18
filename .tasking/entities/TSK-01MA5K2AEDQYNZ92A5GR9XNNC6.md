---
schema: 1
id: TSK-01MA5K2AEDQYNZ92A5GR9XNNC6
kind: task
title: Исправить сбой TestReleaseEndToEnd в CI без git identity
priority: 0
parent: STO-01MA4T5DD5ZAPN7D1TF2X29DHP
created_at: 2026-12-18T22:06:24.717772226Z
updated_at: 2026-12-18T22:49:45.239645792Z
completed_at: 2026-12-18T22:49:45.239645792Z
reopened_at: null
deleted_at: null
---

После включения git.auto_commit по умолчанию TestReleaseEndToEnd (internal/cli) падает в GitHub CI на шаге `go test ./...`: инструмент `tasking_complete` возвращает IsError. Первопричина — на ubuntu-раннере GitHub Actions не сконфигурирована git-подпись (user.name/user.email отсутствуют в глобальной и системной конфигурации), go-git читает подпись через ConfigScoped(SystemScope) от HOME, автокоммит при завершении сущности возвращает ErrAuthorNotConfigured → git_commit_failed. Локально на машинах разработчика с настроенной подписью тест зелёный, поэтому дефект не был пойман до CI.

Что сделать:
- Разобраться, как release e2e должен вести себя без ambient git identity: тестовые фикстуры/конфигурация должны явно задавать подпись (например, user XDG config git overrides или git commit overrides в временном HOME), вместо зависимости от окружения раннера.
- Улучшить диагностику: callReleaseTool печатает только %v []mcp.Content (адрес TextContent), поэтому текст ошибки не виден в логе CI; включать текст ошибки в сообщение теста.
- Убедиться, что все release/MCP e2e тесты, использующие автокоммит, задают подпись явно и не зависят от HOME/глобального git config.

Критерий готовности: `go test ./...` зелёный на раннере без git identity (воспроизводится локально через HOME=/tmp/emptyhome), ошибки инструментов выводятся с текстом.
