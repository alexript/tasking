---
schema: 1
id: SUB-01MANH8VYVAMN7ZRP1KDG21EYG
kind: subtask
title: Документировать priority tools и выполнить проверки
priority: 890
parent: TSK-01MA4SA1S3YTDQSCWA1W1EFTAT
depends_on:
    - SUB-01MANH8VYVHNDF5RJR035TNA73
result: 'docs/mcp-server.md дополнен JSON-примерами tasking_analyze_priorities и tasking_adjust_priorities: filters/defaults, stable recommendation, score/reasons/factors, expected_version, dry_run и apply. Явно описан меньший числовой priority как более высокий. Все 17 JSON-блоков главы валидны. go test ./..., go vet ./... и go build . прошли; coverage 83.7% при минимуме 60%, check-coverage прошёл. go test -race недоступен на windows/arm64. Коммит 3634b14.'
created_at: 2026-12-25T02:42:53.0196396Z
updated_at: 2026-12-25T02:57:12.6629946Z
completed_at: 2026-12-25T02:57:12.6629946Z
reopened_at: null
deleted_at: null
---

Добавить JSON-примеры tasking_analyze_priorities и tasking_adjust_priorities, defaults, dry run и score/reasons; выполнить стандартные проверки и coverage.

<!-- tasking-decompose:fingerprint=d480aaa9cc1cb1679e93880d450b476c932b268f90090aafdf8a45fcdbf5d124:index=1 -->
