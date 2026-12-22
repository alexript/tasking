---
schema: 1
id: TSK-01MA4VB78QA4GRQKQ98ADTDDQ3
kind: task
title: MCP tasking_regression_run_record
priority: 400
parent: STO-01MA4V976QJJR6WB2RQRY8VDEZ
result: |-
    Реализован typed tool tasking_regression_run_record (коммит d53a3ad).

    ## Что сделано
    - internal/mcpserver/regression_tools.go (регистрация в registerRegressionWriteTools): RecordRegressionRunResultInput {case_id, status (pass/fail/blocked/skipped/not_run), note}, RecordRegressionRunInput {plan_id, expected_version, started_at/finished_at (*time.Time, omitempty — по умолчанию текущее время через сервис), results, summary}, RecordRegressionRunOutput {run: RegressionRunView} с RRN-ID, plan digest, полными results и вычисленными counts/overall status (service.SummarizeRegressionRun).
    - Обработчик recordRegressionRunTool → service.RecordRegressionRun (project lock, reloadForWrite, deleted plan → invalid_argument, expected_version → version_conflict, normalizeRegressionResults: unknown/duplicate/missing case и invalid status → invalid_argument, disabled case требует skipped/not_run, append-only run одним ChangeSet regression_run_record одним коммитом). Ошибки обёрнуты domain.WithEntityID(plan_id) — entity_id в structured error указывает RPL-ID.

    ## Тесты
    - TestRegressionRunRecordTool: запись pass-запуска с started/finished timestamps, note и summary → RRN- префикс, PlanID/EntityID/PlanDigest совпадают с версией плана, counts pass=1, overall pass, timestamps распарсены; свежий запуск виден как LatestRun в plan_get; ошибки: unknown plan → not_found, duplicate case → invalid_argument, пустой results (missing enabled case) → invalid_argument, unknown case → invalid_argument, невалидный статус "maybe" → invalid_argument, stale expected_version → version_conflict, deleted план → invalid_argument; после всех неудач на диске ровно 1 запуск.
    - Готовность: неудачные вызовы не пишут run, stdout остаётся JSON-RPC (callTestTool/callRawTool через реальный stdio client).

    ## Важная находка
    - MCP SDK генерирует JSON-схему, где поля без omitempty становятся required: time.Time без указателя ломает вызовы без timestamps ("validating arguments: required: missing properties"). Исправлено на *time.Time + omitempty (паттерн codebase для опциональных полей).

    ## Проверки
    - gofmt, go test ./..., go test -race ./internal/mcpserver, go vet, go build, coverage 84.0% (check-coverage OK); recordRegressionRunTool 100%.

    ## Документация
    - README.md: tool в Regression-списке + абзац (defaults timestamps, правила per-case results, коды ошибок).
    - План-документ DOC-01MAC8TJ9VF5KXW9BJE899823Z (7.2): строка про tasking_regression_run_record.
created_at: 2026-12-18T15:11:50.551072798Z
updated_at: 2026-12-22T10:47:41.234551824Z
completed_at: 2026-12-22T10:47:41.234551824Z
reopened_at: null
deleted_at: null
---

Добавить typed append-only tool с plan_id/expected_version, started/finished timestamps, per-case outcomes/notes и Markdown summary. Output содержит RRN-ID, plan digest, полные результаты и вычисленные counts/overall status; unknown/duplicate/missing cases и stale version дают структурированную ошибку без частичного run, stdout остаётся JSON-RPC.
