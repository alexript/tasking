---
schema: 1
id: TSK-01MAHAZ5W04C7W03285CBNNNTC
kind: task
title: Перерендеринг Markdown-превью по фактической ширине
priority: 60
parent: STO-01MAHAYXKZZD7373F3C4KNXCDR
created_at: 2026-12-23T11:35:46.304946035Z
updated_at: 2026-12-23T12:43:52.161420929Z
completed_at: 2026-12-23T12:43:52.161420929Z
reopened_at: null
deleted_at: null
---

Markdown-превью (сценарий Ctrl+P, персона, критерии) рендерятся по ширине свежесозданного TextView (~13 колонок) и не перерендериваются при resize. Реализовать через общий паттерн detailsPanel (onResize + повторный renderMarkdown по textViewWidth), как сделано в RegressionPlanForm.showPreview, браузере регрессионных планов и Details основного экрана. Тесты SimulationScreen на 120×40 и 80×24.
