---
schema: 1
id: SUB-01MANJ45HVABGS5DZHM8ZQ8HT1
kind: subtask
title: Документировать decomposition tools и выполнить проверки
priority: 890
parent: TSK-01MA4SS7HHM5164ZEYZCYRHEFB
depends_on:
    - SUB-01MANJ45HVCSPGTS84DMWCTM2K
result: docs/mcp-server.md дополнен JSON-примерами find_complex_tasks, plan_decomposition и decompose_task, включая suitability/signals/context, refinement, fingerprint/source version, edited subtasks/dependencies, dry-run и atomic apply. Complexity явно отделена от календарной оценки трудоёмкости. Все 23 JSON-блока валидны. go test ./..., go vet ./... и go build . прошли; coverage 83.7% при минимуме 60%, check-coverage прошёл. go test -race недоступен на windows/arm64. Коммит 3039517.
created_at: 2026-12-25T02:57:47.5793952Z
updated_at: 2026-12-25T03:12:35.28Z
completed_at: 2026-12-25T03:12:35.28Z
reopened_at: null
deleted_at: null
---

Добавить JSON-примеры трёх tools, defaults, dry run и границу оценки трудоёмкости; выполнить стандартные проверки и coverage.

<!-- tasking-decompose:fingerprint=1abba4e5039178cdc0750d22aef2570d51f8257df665a586eeb52a4ca394ac51:index=1 -->
