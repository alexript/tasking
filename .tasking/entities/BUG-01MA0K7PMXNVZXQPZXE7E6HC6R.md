---
schema: 1
id: BUG-01MA0K7PMXNVZXQPZXE7E6HC6R
kind: bug
title: Reload настроек теряет CLI- и Session-слои
priority: 30
parent: TSK-01MA0K1MS1VPVCZNG946HA28GT
created_at: 2026-12-16T23:33:08.893435Z
updated_at: 2026-12-17T09:51:31.690033645Z
completed_at: 2026-12-17T09:51:31.690033645Z
deleted_at: null
---

tui/settings.go:208-212 reload заменяет App.Config = config.Load({ProjectRoot}) без CLI и Session слоёв, тогда как старт (app.go:51) должен их учитывать после подключения CLI-слоя. После каждого сохранения настроек переопределения текущего запуска теряются.
