---
schema: 1
id: TSK-01MA4Q6WV05J5FVJ9JTNFKV5YC
kind: task
title: Сценарий завершения и повторного открытия
priority: 610
parent: STO-01MA4Q5MDWXC8THM1SES1WCCV4
result: 'Добавлен `.tasking/ux/scenarios/complete-reopen-hierarchy.yaml` (version 1): fixture Root epic → Parent story → Parent task + Ready subtask/Ready bug и Standalone task. Сценарий покрывает x для task/subtask/bug, required-result error с неизменным ready state, восстановление через Enter → Result → Save, повторное завершение, автоматический done предков после последнего активного ребёнка, reopen Parent task с восстановлением предков и сохранением результатов/ID. 13 observable criteria включают status error, `entity-form.result`, сохранённые значения, done, Reopened at, entity_count >=6 и main tree. При подготовке найден и исправлен блокер BUG-01MAMP4WA1D03WZNFHGSZ2F8T2 (commit c01ef71): доменная проверка результата и поле Result в TUI. Smoke `UXS-01MAMR3B3SM7TJ1XT00DS8H3KE`: 6 entities и все 13 criteria успешно загружены, корректный finish сохранил `RPT-01MAMR3B3SM7TJ1XT00DS8H3KE` без действий (goal_achieved=false намеренно). Обновлён тест каталога проектных ресурсов; go test ./..., go vet ./..., go build и tasking_validate проходят. Код сценария: commit 29d3e9f Add hierarchy completion UX scenario.'
created_at: 2026-12-18T13:59:34.496744359Z
updated_at: 2026-12-24T19:27:35.3245059Z
completed_at: 2026-12-24T19:27:01.3211804Z
reopened_at: null
deleted_at: null
---

Добавить `complete-reopen-hierarchy`: проверить `x` для task/subtask/bug, автоматическое завершение предков после активных детей и reopen с восстановлением предков. Для subtask/bug без result проверить видимую ошибку и неизменное состояние, затем успешное завершение после задания результата доступным UI-путём.
