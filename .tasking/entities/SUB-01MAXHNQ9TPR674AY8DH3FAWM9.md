---
schema: 1
id: SUB-01MAXHNQ9TPR674AY8DH3FAWM9
kind: subtask
title: Проверить diff изменений относительно базового слоя
priority: 30
parent: TSK-01MAVE76CXPRDN7Y7J43SDWNN7
depends_on:
    - SUB-01MAXHNQ9TPR674AY8DF30YK38
result: 'Добавлен TestLogicDiffScreenComparesProjectWithBuiltin: клавишей p выбирается builtin→project, проверяются обе существующие стороны, removed built-in policy и added project readinessRule, definitions-only readinessRule, n/N и неизменность project-файла после read-only операций; рендер выполняется на SimulationScreen 120×40. Существующие тесты покрывают personal/project и no differences. go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84,6%. Коммит 74cc83d.'
created_at: 2026-12-28T05:23:49.690201152Z
updated_at: 2026-12-28T05:39:53.824979369Z
completed_at: 2026-12-28T05:39:53.824979369Z
reopened_at: null
deleted_at: null
---

Укрепить тесты read-only diff: project/personal изменения относительно built-in, definitions/whole file и навигация изменений на SimulationScreen; выполнить стандартные проверки и покрытие.

<!-- tasking-decompose:fingerprint=e738cc1baa99874610c8faa780ac7725268ae8cdb9afe2cb1a394a2064820090:index=1 -->
