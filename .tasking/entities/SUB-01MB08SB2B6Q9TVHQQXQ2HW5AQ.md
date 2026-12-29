---
schema: 1
id: SUB-01MB08SB2B6Q9TVHQQXQ2HW5AQ
kind: subtask
title: Точечные сервисные выборки для TUI вместо полного снапшота
priority: 30
parent: TSK-01MAZZMPXN3XWVZF9K950MYBQT
depends_on:
    - SUB-01MB08SB2B6Q9TVHQQXNND59CN
    - SUB-01MB08SB2B6Q9TVHQQXPTDKWG7
created_at: 2026-12-29T06:46:14.347439301Z
updated_at: 2026-12-29T06:46:19.312762282Z
completed_at: null
reopened_at: null
deleted_at: null
---

Сервисный API для TUI вида «выбранная сущность + состояние + зависимости + блокирующие» без клонирования всей карты сущностей на каждый шаг; исключить Service.Entities/Snapshot/cloneEntities из горячего пути Select и App.refresh. Публичный API сервиса не должен ломать MCP, ACP и CLI; гонок нет (go test -race).

<!-- tasking-decompose:fingerprint=2726cf403095c1166332bbb9c9a7d1cfd0c8c731ec6d3f116741a94fc5d79152:index=2 -->
