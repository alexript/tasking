---
schema: 1
id: TSK-01MA4S8QP7SK724XF943YCJEF8
kind: task
title: Preview влияния корректировки
priority: 200
parent: STO-01MA4S6K9AXRB8D1BVTDZP1EWK
result: 'Добавлены query.PreviewPriorityChanges и service.PreviewPriorityChanges на изолированной копии snapshot. Реализованы per-ID before/after PriorityMetrics, no_op, затронутые sibling/branch/ReadyWork/PickWork candidates, причины сдвигов и новые tie-breakers. Preview детерминирован и не меняет readiness, dependencies, completion, timestamps, index или Markdown. Обновлён PLAN, добавлены query/service тесты. Коммит: 6938643. go test ./..., go vet ./..., go build . и coverage 83.1% проходят; race недоступен на windows/arm64.'
created_at: 2026-12-18T14:35:31.911191089Z
updated_at: 2026-12-22T01:25:11.2416817Z
completed_at: 2026-12-22T01:25:11.2416817Z
reopened_at: null
deleted_at: null
---

Вычислять before/after diff по каждому ID и изменения sibling/branch/ReadyWork/PickWork ranking с объяснением сдвигов и новых tie-breakers. Preview показывает затронутые кандидаты без изменения readiness, dependencies или completion, использует изолированную копию вычислительного состояния и воспроизводим при тех же данных.
