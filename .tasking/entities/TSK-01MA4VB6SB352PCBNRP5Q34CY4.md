---
schema: 1
id: TSK-01MA4VB6SB352PCBNRP5Q34CY4
kind: task
title: MCP list/get регрессионных планов
priority: 300
parent: STO-01MA4V976QJJR6WB2RQRY8VDEZ
result: |-
    Реализованы read tools tasking_regression_plan_list и tasking_regression_plan_get (коммит 082e0d4).

    ## Что сделано
    - internal/mcpserver/regression_tools.go: ListRegressionPlansInput {entity_id, include_deleted} → ListRegressionPlansOutput {echo фильтров, plans[]}. RegressionPlanView {id, entity_id, title, description, cases[] (id/title/preconditions/steps/expected/priority/enabled), created_at, updated_at, deleted_at, version (PlanVersions), latest_run (LatestRegressionRun с counts через service.SummarizeRegressionRun и overall_status, results, summary, plan_digest, timestamps)}. GetRegressionPlanInput {id, include_runs} → GetRegressionPlanOutput {plan, canonical Markdown (storage.MarshalRegressionPlan), version, latest_run, runs[] при include_runs (история через ListRegressionRuns, sorted created_at/ID)}. Планы возвращают сохранённые данные независимо от состояния родителя (unknown/deleted parent не подменяет данные); фильтр по неизвестному entity_id → пустой список; unknown RPL-ID → structured not_found с entity_id (через domain.WithEntityID в обработчике). Порядок: ListRegressionPlans created_at/ID, детерминированно; повторный вызов воспроизводим.
    - Регистрация: server.registerRegressionReadTools().

    ## Тесты (regression_tools_test.go)
    - Fixture: epic→story→2 task; план с 2 cases для первого, план с 1 case для второго, третий план удалён (DeleteRegressionPlan); 2 runs для первого плана (pass+fail → counts pass 1/fail 1, overall fail).
    - TestRegressionPlanListTool: без фильтров — 2 активных плана в порядке created_at/ID; cases с ID/priority/steps; version exists; latest run с counts/overall/entity/results; у второго плана latest_run отсутствует; entity_id+include_deleted — 2 плана (второй deleted с deleted_at); entity_id=unknown → пустой список; повторный вызов даёт идентичный JSON.
    - TestRegressionPlanGetTool: plan+markdown (--- и title)+version (совпадает с plan.version)+latest run; без include_runs runs отсутствует; include_runs → 2 runs в порядке created_at/ID, counts и plan_digest == version digest, последний run == latest_run; get удалённого плана возвращает данные с deleted_at; RPL-unknown → not_found с entity_id.
    - Замечены доменные правила при фикстуре: enabled case требует ≥1 step (учтено в тесте).
    - Проверки: gofmt, go test ./..., go test -race ./internal/mcpserver, go vet, go build, coverage 83.8% (check-coverage OK).

    ## Документация
    - README.md: строка «Regression: tasking_regression_plan_list, tasking_regression_plan_get» + абзац с описанием.
    - План-документ DOC-01MAC8TJ9VF5KXW9BJE899823Z (7.2): строка про оба инструмента.
created_at: 2026-12-18T15:11:50.059646821Z
updated_at: 2026-12-22T09:31:55.977157113Z
completed_at: 2026-12-22T09:31:55.977157113Z
reopened_at: null
deleted_at: null
---

Добавить `tasking_regression_plan_list` с entity_id/include_deleted и `tasking_regression_plan_get` по RPL-ID. Возвращать детерминированные summaries, cases, latest run и counts, для get также canonical Markdown и run history по optional параметру; unknown/deleted parent не подменяет данные, deleted plans скрыты из list по умолчанию.
