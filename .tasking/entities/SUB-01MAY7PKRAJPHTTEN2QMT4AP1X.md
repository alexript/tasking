---
schema: 1
id: SUB-01MAY7PKRAJPHTTEN2QMT4AP1X
kind: subtask
title: Документация и UX боковых отметок фокуса
priority: 30
parent: TSK-01MAY10R78ZFBDFHZZJAK0TZSN
depends_on:
    - SUB-01MAY7PKRAJPHTTEN2QMQ1CMJ3
result: |-
    Выполнена: обновлены docs, перезаписаны затронутые tape/GIF и 10 из 11 затронутых UX baselines; replay/compare по пути tasking_ux_replay восстановлен исправлением BUG-01MB0NDA8SMEGTHBATDHYQMDCN (коммит фикс+тесты в этой сессии).

    1) Replay-механизм (блокер, устранён): tasking_ux_replay по имени baseline падал «after snapshot is required» для всех baseline'ов, сохранённых без copy_snapshots (после вычистки XDG-ранов — невоспроизводимы навсегда). Исправление: internal/ux/baseline.go — forBaselineStorage (бывш. withoutSnapshots) сохраняет InitialSnapshot (размер терминала для replay) и Before каждого шага (перепривязка координатных кликов), вырезает FinalSnapshot и After; LoadReport валидирует baseline-источник через новый Report.ValidateForReplay (After опционален, присутствующие снапшоты валидируются полностью); replay.go — при отсутствии InitialSnapshot старт на канонических 120×40. Тесты: TestReportValidateForReplayToleratesMissingAfterSnapshots, TestReplayReportReplaysBaselineWithoutCopiedSnapshots; обновлён TestUXBaselinePersistenceAndCompareAfterXDGCleanup. docs/mcp-server.md описывает новую семантику сохранения.

    2) Baselines: replay+compare для 11 затронутых сценариев (формы): 10 обновлены через tasking_ux_save_baseline из fresh finished replay-прогонов — change-theme, create-first-task, dependencies-edit, dependencies-validation, grouping-newcomer, move-entity, search-entity-filters, search-fuzzy-unicode, search-group-sort, settings-display. Все критерии совпали с baseline (у move-entity goal=false в обеих версиях — совпадение), 0 regressed, 0 incompatibilities; дельты находок change-theme/grouping-newcomer — те же rule/скрин/фингерпринт (перефингерпринт метаданных, не UX-изменение). Сохранённые baseline'ы воспроизводимы (InitialSnapshot+Before присутствуют, After вырезан). regression-plan-newcomer НЕ обновлён: replay детерминированно дивергирует от baseline 2026-12-26 — BUG-01MB0PMQE2WF4PSAKMB7081VSG (лишние «Untitled · disabled» кейсы, run выбирает disabled-кейс, критерии history/run_summary падают на regression-plan-form-confirm); baseline оставлен на прежней версии до расследования.

    3) docs: docs/keyboard-controls.md дополнен описанием видимости фокуса — сфокусированное поле отмечено вертикальными барами по обе стороны области ввода, знакоместа резервируются заранее, содержимое и курсор не сдвигаются.

    4) tape/GIF: перезаписаны vhs из корня репо: demo, entity-lifecycle, settings, regression-plans, ux-resources, logic (forms на кадрах); navigation.tape не затронут (форм нет). Записи проверены на завершение без ошибок; в контрольных UX-снапшотах отметки фокуса «┃ … ┃» подтверждены (например, settings step 1: «Save scope: ┃ ┃»).

    5) Стандартные проверки: gofmt, go test ./..., go vet ./..., go build . — зелёные; покрытие internal/ux 81.3%, scripts/check-coverage.sh порог 60% соблюдён. Трудности зафиксированы багами: BUG-01MB0NDA8SMEGTHBATDHYQMDCN (исправлен здесь же), BUG-01MB0PMQE2WF4PSAKMB7081VSG (открыт).
created_at: 2026-12-28T11:48:47.498412295Z
updated_at: 2026-12-29T11:29:49.04981113Z
completed_at: 2026-12-29T11:29:49.04981113Z
reopened_at: null
deleted_at: null
---

Обновить описание видимости фокуса в docs при необходимости, затронутые tape/GIF (settings/entity-lifecycle и остальные формы) и только затронутые UX baselines из fresh finished runs; выполнить replay/compare и стандартные проверки.

<!-- tasking-decompose:fingerprint=2eeed73a21f3ba315d3059772471ef4118a5501efcca5de72b43d99225533731:index=1 -->
