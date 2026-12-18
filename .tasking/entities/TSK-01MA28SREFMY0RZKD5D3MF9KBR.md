---
schema: 1
id: TSK-01MA28SREFMY0RZKD5D3MF9KBR
kind: task
title: Поддержать go install из корня модуля
priority: 37
parent: STO-01MA28SBNHA9B2E431H0J8S232
created_at: 2026-12-17T15:09:15.087269573Z
updated_at: 2026-12-18T07:52:05.495211935Z
completed_at: 2026-12-18T07:52:05.495211935Z
deleted_at: null
---

Изменить структуру проекта так, чтобы программа устанавливалась командой `go install github.com/alexript/tasking@latest` вместо текущей `go install github.com/alexript/tasking/cmd/tasking@latest`.

Сделать корень модуля исполняемым пакетом `main`; при необходимости вынести реализацию команд из cmd/tasking во внутренний пакет, оставив в корневом main.go только запуск. Сохранить имя результирующего бинарника tasking и всё поведение CLI, TUI, MCP и ACP. Обновить пути сборки и встраивания версии в scripts/release.sh, GitHub Actions, командах разработки и тестах.

Обновить README.md, PLAN.md и AGENTS.md: основная команда установки должна указывать на корень модуля, стандартная сборка — выполняться из корня (`go build .` / `go install .`). Удалить или скорректировать устаревшие ссылки на cmd/tasking.

Критерии готовности: `go build .` создаёт рабочий tasking; локальный `GOBIN=<временный каталог> go install .` устанавливает tasking, который успешно выполняет version и штатно запускает основные режимы; после публикации тега проверить целевую команду `go install github.com/alexript/tasking@latest`. Пройти test, race, vet, build и release-проверки.
