---
schema: 1
id: TSK-01MA4X8HHZ9Z4S7SBX284ZD5K7
kind: task
title: Документация и стандартные проверки группировки
priority: 900
parent: STO-01MA4X5B63QK4KQBAJE6BA3YE2
created_at: 2026-12-18T15:45:19.935264378Z
updated_at: 2026-12-25T03:41:37.1271818Z
completed_at: 2026-12-25T03:41:37.1271818Z
reopened_at: null
deleted_at: null
---

Обновить PLAN.md моделью GRP/membership и границей user state; README.md — созданием, переименованием, удалением/restore и перемещением эпиков, секцией «Без группы» и точным XDG-расположением без хранения в проекте. Выполнить gofmt, go test ./..., go test -race ./..., go vet ./..., go build . и coverage-проверку с приоритетом state/service/TUI.
