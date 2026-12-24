---
schema: 1
id: SUB-01MAJCCFGNT7G0XR7JPNKTK8V0
kind: subtask
title: Regression cases в Markdown preview
priority: 512
parent: TSK-01MA4VC5EJEM89M1HAYR5C29CB
depends_on:
    - SUB-01MAJCC94BVPN58NVHFHAK8RFW
result: 'Preview плана показывает draft cases полностью: порядок (нумерованные секции), title (с заглушкой «Untitled case»), priority и явное enabled/disabled состояние в метаСтроке «ID · Priority: N · state», preconditions, steps, expected. Обновление после операций списка (add/duplicate/delete/reorder) и редактирования case покрыто SimulationScreen-тестом TestRegressionPlanFormPreviewReflectsDraftCases. Коммит be545c9; перезаписан docs/demo.gif (vhs v2, бинарник в go/bin обновлён перед записью).'
created_at: 2026-12-23T21:19:45.1734687Z
updated_at: 2026-12-24T11:03:09.872911697Z
completed_at: 2026-12-24T11:03:09.872911697Z
reopened_at: null
deleted_at: null
---

Отображать актуальные cases формы плана в Markdown preview: порядок, title, priority, enabled, preconditions, steps и expected. Preview должен обновляться после операций списка и редактирования case. Тесты SimulationScreen.
