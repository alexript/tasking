---
schema: 1
id: TSK-01MA0K1ZX7TBGCVH9GN1YE402C
kind: task
title: Сделать запись конфигурации атомарной
priority: 30
parent: STO-01MA0JRNJHZABAPDS3A8K3K0Z2
created_at: 2026-12-16T23:30:01.7675343Z
updated_at: 2026-12-17T09:23:12.184626544Z
completed_at: 2026-12-17T09:23:12.184626544Z
deleted_at: null
---

config.Save/ResetProjectOverride пишут os.WriteFile без temp+fsync+rename (config.go:110, 128), тогда как хранилище сущностей и init используют WriteFileAtomic. Прерывание записи оставит частичный YAML в .tasking/config.yaml — файл под контролем версий и общий для команды (PLAN 3.1 атомарность, AGENTS «writes atomic»). Перевести на storage.WriteFileAtomic (или локальный аналог с осторожностью к зависимостям пакетов), тест на прерывание записи.
