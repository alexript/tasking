---
schema: 1
id: TSK-01MA0K1MS1VPVCZNG946HA28GT
kind: task
title: Сохранять CLI/Session слои при reload настроек
priority: 30
parent: STO-01MA0JRNJHZABAPDS3A8K3K0Z2
created_at: 2026-12-16T23:29:50.3695734Z
updated_at: 2026-12-17T14:15:44.601567467Z
completed_at: 2026-12-17T14:15:44.601567467Z
deleted_at: null
---

SettingsScreen.reload (tui/settings.go:208-212) перезагружает конфигурацию через config.Load(config.LoadOptions{ProjectRoot}) без CLI- и Session-слоёв и заменяет App.Config целиком. После сохранения настроек CLI-переопределения текущего запуска и временные сессионные изменения теряются до конца сессии (станет заметно после подключения CLI-слоя). reload должен принимать те же LoadOptions, что были при старте (CLI/Session), или заменять только merged-часть. Полное доказательство в дочернем баге.
