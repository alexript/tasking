---
schema: 1
id: TSK-01MAY4QP33WDTA25PTFN6EQZ01
kind: task
title: Тесты и стандартные проверки
priority: 4000
parent: STO-01MAY4PN3GEYZCN7Q87DQ7M2VZ
depends_on:
    - TSK-01MAY4QFS61A80NMZ0FT4CAZYY
    - TSK-01MAY4QG9YG92YDN4Z591YYQH0
    - TSK-01MAY4QNMXZJXVV43QYBPMR1A4
created_at: 2026-12-28T10:56:56.931544367Z
updated_at: 2026-12-28T10:57:16.61286618Z
completed_at: null
reopened_at: null
deleted_at: null
---

Обновить simulation-screen тесты logic_editor (открытие/закрытие, dirty-статус, Ctrl-S сохраняет точный текст, конфликт внешних изменений, outline-переходы, session restore, таб-переключение, длинные имена вкладок) под курсорную модель gomacs; прогнать gofmt, go test ./..., go test -race ./..., go vet ./..., go build . и check-coverage.sh с порогом 60%.
