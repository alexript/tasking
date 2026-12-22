---
schema: 1
id: TSK-01MA4VB7091JYY7TST125XBAQY
kind: task
title: MCP update/delete/restore регрессионных планов
priority: 400
parent: STO-01MA4V976QJJR6WB2RQRY8VDEZ
result: |-
    Реализованы typed tools tasking_regression_plan_update, tasking_regression_plan_delete и tasking_regression_plan_restore (коммит 15f79b9).

    ## Что сделано
    - internal/mcpserver/regression_tools.go, регистрация в registerRegressionWriteTools:
      - UpdateRegressionCaseInput {id (optional, сохраняется), title, preconditions, steps, expected, priority (nil→0), enabled (nil→true)}; UpdateRegressionPlanInput {id, expected_version, title/description/cases как указатели (опущенное не меняется, cases — полный упорядоченный список с заменой)}; UpdateRegressionPlanOutput {changed, plan, markdown, version, case_summary}.
      - RegressionPlanMutationInput {id, expected_version} и RegressionPlanChangedOutput {changed, plan, version} для delete/restore.
      - Обработчики проходят через service.UpdateRegressionPlan/DeleteRegressionPlan/RestoreRegressionPlan (project lock, mutateRegressionPlan, expected_version → version_conflict, Touch только при изменении, один ChangeSet regression_plan_update/delete/restore одним коммитом, watcher-события после записи). Ошибки оборачиваются domain.WithEntityID(RPL-ID): unknown → not_found, deleted plan при update → invalid_argument, невалидные cases → invalid_argument, stale версия → version_conflict.
      - Идемпотентность: повторный delete уже удалённого и restore активного возвращают changed=false без записи (service возвращает false до WriteRegressionPlanResourceAtomic). Run history не затрагивается ни одной операцией.

    ## Тесты
    - TestRegressionPlanUpdateTool: metadata + полный переупорядоченный список с сохранением RLC-ID (order [1,0]) → changed=true, LatestRun с counts 1/1 сохранён, case_summary 2/2, markdown с новым title; повтор идентичного update → changed=false и digest не изменился; кейс без ID получает свежий RLC- ID (3 кейса, disabled подсчитан); stale expected_version → version_conflict; update удалённого плана → invalid_argument; unknown → not_found с entity_id.
    - TestRegressionPlanDeleteRestoreTool: restore удалённого → changed=true (DeletedAt nil), повтор → changed=false; delete второго плана → changed=true, повтор → changed=false; delete первого (с 2 запусками) не меняет run history (include_runs: 2 запуска, LatestRun fail=1); stale expected_version при delete → version_conflict; unknown restore → not_found.
    - Проверки: gofmt, go test ./..., go test -race ./internal/mcpserver, go vet, go build, coverage 84.0% (check-coverage OK); updateRegressionPlanTool 78.3%, delete/restore и mutation output 100%.

    ## Документация
    - README.md: три инструмента добавлены в Regression-список + абзац (сохранение IDs, идемпотентность, коды ошибок).
    - План-документ DOC-01MAC8TJ9VF5KXW9BJE899823Z (7.2): строка про update/delete/restore.
created_at: 2026-12-18T15:11:50.281991345Z
updated_at: 2026-12-22T10:41:56.32509829Z
completed_at: 2026-12-22T10:41:56.32509829Z
reopened_at: null
deleted_at: null
---

Добавить typed `tasking_regression_plan_update`, `tasking_regression_plan_delete` и `tasking_regression_plan_restore` с id/expected_version. Update принимает metadata и полный ordered cases с сохранением IDs, Delete/Restore идемпотентны и возвращают changed=false при повторе; version conflict и invalid cases отклоняют всю запись, run history остаётся неизменной.
