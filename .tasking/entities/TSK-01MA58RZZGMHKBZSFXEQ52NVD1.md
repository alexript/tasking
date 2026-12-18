---
schema: 1
id: TSK-01MA58RZZGMHKBZSFXEQ52NVD1
kind: task
title: Устранить сбои полного набора тестов на Windows
priority: 0
parent: STO-01MA4V97N97WKPB94X0J9DTBBE
created_at: 2026-12-18T19:06:33.3281413Z
updated_at: 2026-12-18T19:07:53.0295307Z
completed_at: 2026-12-18T19:07:53.0295307Z
deleted_at: null
---

Полный запуск `go test ./...` на Windows/arm64 выявил независимые первопричины в Git-интеграции, watcher, ACP и тестовой инфраструктуре. Задача группирует исправления, необходимые для стабильного прохождения полного набора тестов и сквозного release-сценария на Windows.
