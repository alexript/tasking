---
schema: 1
id: BUG-01MB0NDA8SMEGTHBATDHYQMDCN
kind: bug
title: tasking_ux_replay отклоняет baseline, сохранённый без copy_snapshots (after snapshot is required)
priority: 30
parent: TSK-01MA287TPKV6EGYMJTA8WYN69T
created_at: 2026-12-29T10:26:51.801693199Z
updated_at: 2026-12-29T10:26:51.801693199Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Наблюдаемое поведение (агент, 2026-12-29)

`tasking_ux_replay` по имени сохранённого baseline падает: `validate baseline change-theme report: steps[0]: after snapshot is required`. Воспроизведено для baseline change-theme (и структурно для всех baseline'ов, сохранённых без `copy_snapshots`: ready-work-ranking, documents-markdown-view, settings-display, search-*, dependencies-*, move-entity, regression-plan-newcomer, grouping-newcomer, create-first-task, tree-*, trash-restore, ready-work-empty-refresh, delete-confirm-cancel и др.). Старые XDG-раны исходных отчётов уже вычищены, т.е. replay для таких baseline недоступен никаким способом.

## Причина (проверено по коду, 2026-12-29)

1. `tasking_ux_save_baseline` по умолчанию (copy_snapshots=false) вырезает снапшоты из встроенного отчёта: `withoutSnapshots` обнуляет InitialSnapshot/FinalSnapshot и Before/After каждого шага (internal/ux/baseline.go:251-266).
2. Загрузка baseline для replay валидирует встроенный отчёт через `Report.Validate` (internal/ux/baseline.go:233), а `Step.Validate` требует непустой `After` (internal/ux/types.go:826-828: «after snapshot is required»).
3. Документация (docs/mcp-server.md, раздел tasking_ux_replay) обещает: «If the XDG run is absent, report_id can reference the embedded report by its source report ID or the baseline's stable name, so versioned baselines remain replayable after state cleanup or transfer» — для baseline, сохранённых с дефолтным copy_snapshots=false, это обещание не выполняется.

Действия для replay (action log, expectations, criteria, findings, evidence_ids) в baseline сохраняются — не хватает только снапшотов, которые replay всё равно пересоздаёт заново при повторном исполнении действий.

## Требуемое поведение (направление, решить при выполнении)

- Вариант (а): replay из baseline (по имени или source_report_id) не требует по-шаговых снапшотов — для воспроизведения достаточно action log; валидация отчёта в режиме replay учитывает, что снапшоты вырезаны при сохранении (например, отдельная валидация replay-источника без требования After, с проверкой что вырезание выполнено самим `withoutSnapshots`, а не повреждением).
- Вариант (б): save_baseline сохраняет минимально достаточные для replay данные всегда (например, copy_snapshots по умолчанию true), сохранив возможность экономного сохранения.
- Выбранный вариант не должен ломать существующие сохранённые baseline (их структура в .tasking/ux/baselines остаётся совместимой) и детерминизм артефактов.
- docs/mcp-server.md обновить в соответствии с выбранным поведением.

## Проверки

- Replay baseline, сохранённого с copy_snapshots=false (например, change-theme), выполняется по имени; итоговый отчёт содержит replay_of_report_id и сравним через tasking_ux_compare.
- Replay baseline с copy_snapshots=true (например, find-and-edit-task) не регрессирует.
- Повреждённый/усечённый baseline по-прежнему отклоняется с внятной ошибкой.
- Существующие тесты internal/ux (baseline, archive, legacy) проходят; добавлены тесты на replay snapshot-less baseline.
- Стандартные gofmt/go test/-race/vet/build/coverage.

## Влияние

Среднее-высокое для сопровождения UX baselines: правило AGENTS.md «обновлять затронутые baselines через replay из fresh finished runs» невыполнимо для большинства существующих baseline; после вычистки XDG-ранов baseline невоспроизводим навсегда, что превращает сопровождение регрессий в ручное перепроигрывание сценариев агентом.

## Файлинг

Конвенция TSK-01MAGV5GR7WYW0V4PZQQHBPV4Q/TSK-01MAHF6512RE1XQGN73HR5HXWX: баг создан под открытой задачей TSK-01MA287TPKV6EGYMJTA8WYN69T, под которой возникло затруднение; при появлении отдельного контейнера по надёжности UX-инструментов — перенести.
