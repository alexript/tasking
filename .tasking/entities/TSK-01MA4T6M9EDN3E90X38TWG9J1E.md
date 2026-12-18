---
schema: 1
id: TSK-01MA4T6M9EDN3E90X38TWG9J1E
kind: task
title: Слои конфигурации git.auto_commit
priority: 0
parent: STO-01MA4T5D458B7N52ZSZKFSDT3A
created_at: 2026-12-18T14:51:51.47067503Z
updated_at: 2026-12-18T15:18:27.967312353Z
completed_at: null
deleted_at: null
---

Добавить `git.auto_commit.enabled` с default true, author overrides и настройки шаблонов в built-in/system/user/project/CLI/session приоритете. Показывать effective value и источник в diagnostics/settings; project config подходит для VCS, session и XDG state не коммитятся, секреты запрещены. Отключение фиксирует само изменение конфигурации последним коммитом и прекращает последующие.
