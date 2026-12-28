---
schema: 1
id: TSK-01MAVE2QPXKDN7F7J4MZJXZZ2R
kind: task
title: Документация расширения и переопределения логики
priority: 30
parent: STO-01MAPSTZ0XH4H6RVS6Y7QB1MK9
depends_on:
    - TSK-01MAVE2QBE3RPD81BG8KTMCQWC
result: 'docs/business-logic.md содержит персональный полный пример readinessRule и проектный пример .tasking/logic/readiness.lisp, который сохраняет blocked и не возвращает open для активных детей; описаны layer precedence и `tasking logic validate`. Пример проверен на изолированном проекте с personal+project слоями: `logic valid`. План DOC-01MAC8TJ9VF5KXW9BJE899823Z обновлён через реальный MCP tasking_document_update разделом «Расширение и переопределение слоёв». Коммиты 5ea7363 (`docs: add layered logic override examples`) и b92af1f (обновление плана Tasking).'
created_at: 2026-12-27T09:42:32.925997258Z
updated_at: 2026-12-28T00:13:50.573308515Z
completed_at: 2026-12-28T00:13:50.573308515Z
reopened_at: null
deleted_at: null
---

Пользовательская документация: глава docs с примерами расширения и переопределения (проектно в .tasking/logic и персонально в XDG config dir). Обновление плана проекта. Критерий готовности: рабочий пример расширения в docs, конфликты слоёв разрешаются детерминированно и покрыты тестами. Часть истории STO-01MAPSTZ0XH4H6RVS6Y7QB1MK9.
