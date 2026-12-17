---
schema: 1
id: BUG-01MA0K8KR0FCS89TD19HNW18BE
kind: bug
title: Недетерминированный выбор узла без сохранённого selection
priority: 35
parent: TSK-01MA0K3H1CZHS8BQ8DVY1Y4A9T
created_at: 2026-12-16T23:33:38.6883757Z
updated_at: 2026-12-17T10:51:52.69992515Z
completed_at: 2026-12-17T10:51:52.69992515Z
deleted_at: null
---

app.go:184-188 for _, node := range a.nodes (map) — случайный начальный узел; Select(a.selected) с устаревшим ID; app.go:195-197 молча глотает ошибку Get, оставляя панель Details от предыдущей сущности. Воспроизведение: удалить выбранную сущность внешним редактором, перезапустить без сохранённого selection — выбор недетерминирован.
