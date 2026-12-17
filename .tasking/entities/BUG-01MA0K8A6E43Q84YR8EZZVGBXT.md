---
schema: 1
id: BUG-01MA0K8A6E43Q84YR8EZZVGBXT
kind: bug
title: Строка подсказок навсегда заменяется после ошибки или сообщения
priority: 15
parent: TSK-01MA0K2W9AWEJ82NX4VRSF6SNZ
created_at: 2026-12-16T23:33:28.9106511Z
updated_at: 2026-12-17T07:52:20.656672914Z
completed_at: 2026-12-17T07:52:20.656672914Z
deleted_at: null
---

forms.go:307-310 setError меняет текст Status; status.go:20-25 SetText сбрасывает hints=false; восстановление SetHints только в app.go:129 и bindings.go:74. После первой ошибки или сообщения «Settings saved»/«External change reloaded» подсказки не возвращаются до перезапуска.
