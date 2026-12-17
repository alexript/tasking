---
schema: 1
id: TSK-01MA0K2EWTCJ0H4V51BTPY9B4N
kind: task
title: Определить системный конфигурационный слой для Windows
priority: 40
parent: STO-01MA0JRNJHZABAPDS3A8K3K0Z2
created_at: 2026-12-16T23:30:17.1143713Z
updated_at: 2026-12-17T11:06:02.830653175Z
completed_at: 2026-12-17T11:06:02.830653175Z
deleted_at: null
---

PLAN 4 слой 2: жёсткий дефолт XDG_CONFIG_DIRS = /etc/xdg (config.go:294-295, theme/load.go:149-150) на Windows бессмыслен — путь не существует, системный слой мёртв без явно заданной переменной. Определить платформозависимый дефолт (например, ProgramData/tasking) или документировать поведение на Windows; тест дефолтов на обеих платформах.
