---
schema: 1
id: TSK-01MA25V5VEJF1H2D0DWD39M9BS
kind: task
title: Добавить исследовательский конструктор App и загрузку fixtures
priority: 21
parent: STO-01MA25S2TSQPY22YGY1P4GG525
created_at: 2026-12-17T14:17:35.854128118Z
updated_at: 2026-12-30T23:39:49.979907046Z
completed_at: 2026-12-30T23:39:49.979907046Z
reopened_at: 2026-12-29T07:45:11.494110638Z
deleted_at: null
---

Расширить конструкцию tui.App явными исследовательскими зависимостями: временный service.Service, config.Config, theme.Registry, начальная state.Session, отключённое сохранение session state и управление watcher. Не изменять XDG-переменные процесса.

Добавить создание временного корня, storage.Initialize и загрузку fixture исключительно через публичные операции service.Service.

## Критерии готовности
- UX App использует временное хранилище и изолированную конфигурацию.
- Session state не записывается в пользовательский XDG state.
- Тесты подтверждают корректную иерархию fixture и неизменность исходного проекта.
