---
schema: 1
id: SUB-01MB3CJDB1NKZ7B04TKBD5GK3J
kind: subtask
title: Docs, tape/GIF и UX baselines контраста тем
priority: 60
parent: TSK-01MAXWHYK20ANBQYV72D6H8TVZ
depends_on:
    - SUB-01MB3CJDB1NKZ7B04TK6C5EGEN
    - SUB-01MB3CJDB1NKZ7B04TK9BCHRSY
created_at: 2026-12-30T11:50:04.897945883Z
updated_at: 2026-12-30T11:50:04.897945883Z
completed_at: null
reopened_at: null
deleted_at: null
---

Обновить docs/configuration.md: правила контраста (порог 4.5:1, фактические пары текста и фона, поведение диагностики при загрузке пользовательской темы) для авторов кастомных тем. Сверить и при изменении отображения обновить затронутые *.tape/GIF (в т.ч. settings/change-theme и demo при необходимости; снимать цветные кадры с учётом NO_COLOR окружения — env -u NO_COLOR и объективная проверка наличия цветных пикселей кадра). Прогнать затронутые UX-сценарии (особенно change-theme) на свежем нестейлом MCP (проверить tasking_server_info и пересобрать/перезапустить MCP по AGENTS.md) и сохранить только затронутые baselines через tasking_ux_save_baseline из fresh finished runs, выполнить compare. Стандартные test/race/vet/build и coverage ≥60%.

<!-- tasking-decompose:fingerprint=e7a9b6b2ddbf0df7645f00e6e70b90d638fb80284e52358d05468ea02c2588ca:index=4 -->
