---
schema: 1
id: TSK-01MA4RABA3M6P4P9B328QBNKFV
kind: task
title: Версии и совместимость scenario
priority: 200
parent: STO-01MA4R6G8CF3NTA1KFR6D51WTA
result: 'Реализовано (коммит b8339eb). Семантика версий: scenario.version и fixture.version — pin-ревизии содержимого (Validate принимает положительные версии не ниже OldestSupportedScenario/FixtureVersion=1; отчёты закрепляют любые положительные scenario_version/fixture_version, format-версии report_version/rules_version остались строгими). Service-гейт в writeUXResources (под project lock): для scenario-ресурсов строгое парсирование и Validate нового содержимого (неизвестные поля/неположительные версии отклоняются без перезаписи), сравнение со старым файлом через ux.CompareScenarios — удаление/модификация существующих fixture-сущностей и criteria, понижение версий — несовместимые изменения; без повышения version запись отклоняется ux.ScenarioIncompatibleError с причинами и затронутыми baselines и отчётами (ux.FindScenarioImpact: новый BaselineStore.List, Store.List по runs-zip). Явная миграция: ux.MigrateScenarioContent (минимальная текстовая правка строки version, проверка повторным парсом) + service.MigrateUXScenario (CAS по ExpectedVersion, операция ux.migrate, возвращает Old/New для diff) и service.UXScenarioImpact. Совместимые изменения (добавление сущностей/критериев, goal/title/max_steps) без повышения версии разрешены. Существующие create-first-task, find-and-edit-task, change-theme (version 1) воспроизводимы. План-документ дополнен. Проверки: gofmt, go test ./..., race (ux/service/tui/mcpserver), vet, build, покрытие 82.7%.'
created_at: 2026-12-18T14:18:56.195750649Z
updated_at: 2026-12-21T14:14:08.055679575Z
completed_at: 2026-12-21T14:14:08.055679575Z
reopened_at: null
deleted_at: null
---

При изменении несовместимых fixture/criteria требовать повышение version и показывать затронутые baselines/replay history. Реализовать явную миграцию копии с diff, чтение поддерживаемых старых версий и отказ неизвестных полей/версий без перезаписи; существующие `create-first-task`, `find-and-edit-task`, `change-theme` сохранить воспроизводимыми.
