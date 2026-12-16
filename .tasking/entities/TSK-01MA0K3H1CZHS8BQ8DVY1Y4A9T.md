---
schema: 1
id: TSK-01MA0K3H1CZHS8BQ8DVY1Y4A9T
kind: task
title: Детерминировать выбор узла по умолчанию в дереве
priority: 35
parent: STO-01MA0JRT2BNFPFXQS8CMR14YQX
created_at: 2026-12-16T23:30:52.0769524Z
updated_at: 2026-12-16T23:30:52.0769524Z
completed_at: null
deleted_at: null
---

app.go:184-188 при отсутствии сохранённого selection перебирает map a.nodes (случайный порядок) и выбирает случайный узел, затем Select(a.selected) со устаревшим/удалённым ID; Select (app.go:195-197) молча глотает ошибку Get, оставляя старые Details. Детерминированный выбор (первый эпик по отсортированным ID), обработка отсутствующей сущности в Select; тест. Полное доказательство в дочернем баге.
