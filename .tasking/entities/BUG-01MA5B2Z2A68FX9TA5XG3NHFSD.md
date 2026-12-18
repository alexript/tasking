---
schema: 1
id: BUG-01MA5B2Z2A68FX9TA5XG3NHFSD
kind: bug
title: expected_version недоступен MCP-клиентам
priority: 10
parent: TSK-01MA5B2R4KDWTEARMV9224STJW
result: '`EntityView` теперь содержит typed `version: storage.Version` (`digest`, `exists`). Общий `makeEntityView` используется для get/search/ready/pick_work/resources/resultов мутаций; tree строится через тот же helper и `Service.Version`, поэтому digest доступен во всех представлениях сущности. Ответ create/update содержит версию нового canonical Markdown и пригоден для следующего CAS. README и PLAN документируют схему, пример `expected_version` и `version_conflict`. Расширен реальный двухпроцессный MCP test: create/get возвращают одинаковый непустой digest; writer меняет сущность; reader со старым digest получает structured `version_conflict`; reader с актуальной версией успешно обновляет задачу; `storage.FileVersion` на диске совпадает с версией ответа. Коммит `3435324` (`feat: expose MCP entity versions`). Полные `go test ./...`, `go test -race ./...`, `go vet ./...`, `go build .` прошли.'
created_at: 2026-12-18T19:46:57.226923269Z
updated_at: 2026-12-18T23:52:55.415321221Z
completed_at: 2026-12-18T23:52:55.415321221Z
reopened_at: null
deleted_at: null
---

`tasking_update` принимает `expected_version` (internal/mcpserver/write_tools.go:27), но EntityView (internal/mcpserver/resources.go:16), ресурсы и результаты мутаций не возвращают digest файла, инструмента для получения версии нет. Optimistic locking недоступен агентам: все обновления идут last-write-wins, чужие правки перезаписываются молча. Исправление отслеживается задачей TSK-01MA5B2R4KDWTEARMV9224STJW.
