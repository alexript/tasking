---
schema: 1
id: TSK-01MA4RABE10E95A7N46XSWYH62
kind: task
title: Изолированная проверка scenario из TUI
priority: 500
parent: STO-01MA4R6G8CF3NTA1KFR6D51WTA
created_at: 2026-12-18T14:18:56.321953248Z
updated_at: 2026-12-18T15:21:43.034075607Z
completed_at: null
deleted_at: null
---

Добавить действие Validate/Smoke: загрузить сохранённый scenario, выбрать persona и размер, вызвать реальный `tasking_ux_start`, показать первый snapshot и criteria, затем завершить через finish. Ошибки fixture, unknown controls и step limit возвращаются в редактор; исходные `.tasking`, пользовательская конфигурация и session state не изменяются.
