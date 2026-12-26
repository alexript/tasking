---
schema: 1
id: BUG-01MASS97ZC6XMMWP7ZCBESYDFX
kind: bug
title: 'ready-work-ranking: критерий priority_ranking ожидал p100, который не рендерится на экране Ready Work'
priority: 10
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: 'Исправлено в рамках SUB-01MAS5RJAKSMG4D3WE8PEWWFB8: .tasking/ux/scenarios/ready-work-ranking.yaml version 2, expected ''100''. Проверено повторным прогоном (10/10 критериев, findings=0) и replay без ошибок версий.'
created_at: 2026-12-26T18:19:51.660354727Z
updated_at: 2026-12-26T18:20:07.688524687Z
completed_at: 2026-12-26T18:20:07.688524687Z
reopened_at: null
deleted_at: null
---

## Проблема (обнаружено при записи baseline ready-work-ranking, 2026-12-26)

Критерий `priority_ranking` сценария `.tasking/ux/scenarios/ready-work-ranking.yaml` (version 1) объявлял `expected: p100` на странице `ready`. Экран Ready Work рендерит колонку Priority как `100` (без префикса p; формат p100 используется только в дереве main), поэтому критерий не мог выполниться ни на одном снапшоте — отчёт получал failed_criteria=1 независимо от поведения TUI. Это заблокировало запись чистого baseline.

## Что сделано

- `expected` изменён на `'100'`, version сценария поднята до 2.
- Повторный прогон: 10/10 критериев, findings=0; replay без ошибок версий.
- Baseline `ready-work-ranking` сохранён из отчёта RPT-01MASS502D8BRT7999EQR2F6T8.

## Вывод для будущих сценариев

Ожидания критериев должны проверяться против фактического рендеринга целевой страницы (канонический текст снапшота), а не по аналогии с другими экранами.
