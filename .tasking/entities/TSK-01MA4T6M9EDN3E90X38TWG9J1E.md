---
schema: 1
id: TSK-01MA4T6M9EDN3E90X38TWG9J1E
kind: task
title: Слои конфигурации git.auto_commit
priority: 0
parent: STO-01MA4T5D458B7N52ZSZKFSDT3A
result: 'Добавлены `git.auto_commit.enabled=true`, author/committer name/email overrides и per-operation `templates` во встроенные defaults и все существующие слои built-in → system XDG → user XDG → project → CLI → session. `Config.GitAutoCommit` возвращает typed effective config; типы enabled/signature/templates проверяются после merge и перед Save, пустые/не строковые шаблоны отклоняются, project secret validation распространяется на Git-поля. `ShouldAutoCommitConfigSave` фиксирует правило выбора по значению до project-save: отключающее изменение остаётся последним коммитимым, последующие — нет; user XDG исключён. Добавлены CLI flags `--git-auto-commit`, author/committer overrides и повторяемый `--git-template operation=template`. Settings поддерживает редактирование, Save/Apply session/reset и effective values/sources; Diagnostics содержит отдельную Git-панель. Session/CLI не записываются в project/XDG файлы. README и все девять locale catalogs обновлены. Тесты покрывают приоритеты и источники, CLI, секреты, неверные типы, project-only diff, reset, session и правило отключения. Пройдены `go test ./...`, `go test -race ./...`, `go vet ./...`, `go build .`; покрытие 84.4%.'
created_at: 2026-12-18T14:51:51.47067503Z
updated_at: 2026-12-18T16:43:26.917522219Z
completed_at: 2026-12-18T16:43:26.917522219Z
deleted_at: null
---

Добавить `git.auto_commit.enabled` с default true, author overrides и настройки шаблонов в built-in/system/user/project/CLI/session приоритете. Показывать effective value и источник в diagnostics/settings; project config подходит для VCS, session и XDG state не коммитятся, секреты запрещены. Отключение фиксирует само изменение конфигурации последним коммитом и прекращает последующие.
