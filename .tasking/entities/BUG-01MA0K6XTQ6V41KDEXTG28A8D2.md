---
schema: 1
id: BUG-01MA0K6XTQ6V41KDEXTG28A8D2
kind: bug
title: blocks всегда null в tasking://tree и tasking_tree
priority: 30
parent: TSK-01MA0JYD3G5P0HTJTBQ22471DT
created_at: 2026-12-16T23:32:43.4797502Z
updated_at: 2026-12-16T23:32:43.4797502Z
completed_at: null
deleted_at: null
---

resources.go:118-123 строит EntityView узлов tasking://tree и tasking_tree без вычисления Blocks; тег без omitempty (resources.go:24) даёт "blocks": null во всех узлах дерева, тогда как в ready/get/search/entity ресурсе Blocks вычисляется (resources.go:103). Несогласованность представлений для агентов.
