---
schema: 1
id: TSK-01MA4VB6HVDEA1F0HV1N6NECCK
kind: task
title: MCP tasking_regression_plan_create
priority: 400
parent: STO-01MA4V976QJJR6WB2RQRY8VDEZ
result: |-
    Реализован typed tool tasking_regression_plan_create (коммит 21fd581).

    ## Что сделано
    - internal/mcpserver/regression_tools.go: CreateRegressionCaseInput {title, preconditions, steps, expected, priority (nil→0), enabled (nil→true)}, CreateRegressionPlanInput {entity_id, title, description, cases}, CreateRegressionPlanOutput {plan (RegressionPlanView с RPL-ID, cases, version), markdown (canonical), version, case_summary {total, enabled, disabled}}.
    - Обработчик createRegressionPlanTool: преобразование input-кейсов в domain.RegressionCase → service.CreateRegressionPlan (project lock, reloadForWrite, validateRegressionTarget — активный неудалённый task/subtask/bug, domain.NewRegressionPlan + SetCases с присвоением RLC-ID, один ChangeSet regression_plan_create одним коммитом, watcher-события после записи) → regressionPlanView + storage.MarshalRegressionPlan + вычисленная case summary. Ошибки оборачиваются domain.WithEntityID(entity_id): unknown target → not_found, epic/story или deleted target, пустой title, невалидный case (активному нужны title, expected, хотя бы один непустой шаг; negative priority; дубликаты ID невозможны — IDs генерируются) → invalid_argument; никаких частичных файлов или index entries (валидация до первой записи).
    - Регистрация: новый server.registerRegressionWriteTools в server.go (точка для последующих write-инструментов регрессионных планов).

    ## Тесты
    - TestRegressionPlanCreateTool: создание с 2 кейсами (priority 5 + disabled default 0), RPL- префикс, case_summary 2/1/1, markdown с --- и заголовком, version digest совпадает с plan.Version, LatestRun nil; повторное чтение через tasking_regression_plan_get даёт идентичный markdown и digest.
    - TestRegressionPlanCreateToolErrors: unknown entity → not_found с entity_id; epic как target → invalid_argument; case без непустых шагов → invalid_argument; пустой title → invalid_argument; после всех ошибок на диске ровно 2 плана у target (first + deleted), частичных записей нет.
    - Проверки: gofmt (плюс исправлено предсуществующее смещение выравнивания в internal/storage/changeset.go), go test ./..., go test -race (mcpserver+service), go vet, go build, coverage 84.0% (check-coverage OK); createRegressionPlanTool 89.5%, regressionCaseSummary 100%.

    ## Документация
    - README.md: tool добавлен в Regression-список + абзац (defaults кейсов, case summary, коды ошибок).
    - План-документ DOC-01MAC8TJ9VF5KXW9BJE899823Z (7.2): строка про tasking_regression_plan_create.
created_at: 2026-12-18T15:11:49.81987745Z
updated_at: 2026-12-22T10:37:36.81637504Z
completed_at: 2026-12-22T10:37:36.81637504Z
reopened_at: null
deleted_at: null
---

Зарегистрировать typed tool с entity_id, title, description и начальными cases, проверяя допустимый родительский kind и доменные поля. Output возвращает созданный RPL-ID, полный plan, canonical Markdown, version и вычисленную case summary; ошибки не создают частичного файла или index entry.
