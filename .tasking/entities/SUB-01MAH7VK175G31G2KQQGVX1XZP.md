---
schema: 1
id: SUB-01MAH7VK175G31G2KQQGVX1XZP
kind: subtask
title: Ядро браузера регрессионных планов
priority: 500
parent: TSK-01MA4VC5C3SCS78DX8HRR12KDZ
result: 'Ядро браузера реализовано. Действие regression.list на клавише g открывает RegressionPlansScreen для task/subtask/bug: таблица планов (title, число cases, latest outcome по SummarizeRegressionRun или not run, updated_at), пустое состояние, Preview по Up/Down и клику, Enter открывает план в режиме чтения (структурированный Markdown без YAML front matter), Esc возвращает к исходной сущности через selectNode. Preview и просмотрщик перерендериваются при смене ширины (паттерн detailsPanel), так как свежий tview.TextView имеет rect 15x10 и печёт markdown на ширину 13. Ключи локалей добавлены во все 9 локалей через localetl, validate OK. Клавиша p была занята тестом переопределения клавиш, выбрана свободная g. Тесты: TestRegressionPlansBrowser, TestRegressionPlansEmptyState (SimulationScreen 120x40); go test ./..., go vet, go build, go test -race ./internal/tui ./internal/service — зелёные. Коммит 4e234d3.'
created_at: 2026-12-23T10:41:22.983744202Z
updated_at: 2026-12-23T10:56:24.566633396Z
completed_at: 2026-12-23T10:56:24.566633396Z
reopened_at: null
deleted_at: null
---

Действие на main tree для task/subtask/bug открывает список активных планов: title, число cases, latest outcome (статус последнего запуска или not run), updated_at; пустое состояние. Preview обновляется по Up/Down и клику, Enter открывает план в режиме чтения (canonical Markdown), Esc возвращает к исходной сущности. Локали en-US и ru-RU через localetl, тесты TUI через SimulationScreen.

<!-- tasking-decompose:fingerprint=b955d968e1e9f5b7285938ee8beab4d50e7b2f072b6fbd8d237d3b62e61d323d:index=0 -->
