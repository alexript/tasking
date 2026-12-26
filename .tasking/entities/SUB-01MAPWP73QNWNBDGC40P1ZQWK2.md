---
schema: 1
id: SUB-01MAPWP73QNWNBDGC40P1ZQWK2
kind: subtask
title: Обновить UX baselines и tape/GIF для изменённых форм
priority: 30
parent: TSK-01MAPR05HCX0CKBRJKKQJGDSSQ
depends_on:
    - SUB-01MAPWNQV16M108VSXCGDK8MVW
    - SUB-01MAPWNZ9NEPXAH8Q1CE4Q923B
result: |-
    Выполнено (коммиты fc89e63, 91fc873; delete-confirm-cancel — авто-коммит сервера 222d174).

    ## Что сделано

    1. **Опробованы все 14 baselines** через реплей исходных отчётов + compare по находкам, критериям и метрикам.
    2. **Обновлены 4 устаревших baseline** из свежих завершённых прогонов: move-entity (старый нёс 6 deadlocks — артефакт случайного порядка сиблингов, исправленного в 0959baa), complete-reopen-hierarchy, dependencies-validation, tree-navigation (последние три записаны до рестайлинга форм / с интерактивными находками). delete-confirm-cancel обновлён ранее в рамках этой же сессии. Итоговый контрольный прогон: все 14 baselines compare-clean (нет new/regressed/fixed находок, критерии и метрики совпадают) — регрессионный детектор даёт нулевые ложные диффы по изменённым формам.
    3. **Перезаписаны затронутые tape/GIF**: demo, entity-lifecycle, settings, regression-plans (все показывают формы; записаны свежим бинарником с бэндами полей, визуально проверены). navigation.tape форм не содержит — без изменений. Ссылки в README.md и главах docs проверены, все валидны.

    ## Важная находка сессии (зафиксирована как BUG-01MARZN7PT78J3C8EJ16SFKQHX)

    MCP-сервер на момент начала работы был устаревшим относительно git HEAD (server_info: server_stale=true — собран до коммита 0959baa с фиксом детерминизма). Реплеи через stale-сервер оставались недетерминированными (dependencies-edit в одном прогоне достигал goal, в другом — нет), а tasking_ux_save_baseline не предупреждает об устарелости. Бинарник пересобран и установлен (~/go/bin/tasking), baselines обновлены детерминированными прогонами текущего кода. **Рекомендуется перезапустить MCP-сервер** редактора, чтобы дальнейшие UX-операции шли через свежий код. Предложения по защите (warning в tasking_ux_replay/save_baseline + флаг подтверждения + заметка в AGENTS.md) — в описании бага.

    ## Проверки

    go build ./..., go test (domain, ux, tui) — зелёно. Полный go test ./... и go vet зелёные ранее в сессии; go test -race чист для затронутых пакетов (кроме пресуществующей гонки BUG-01MAQ7F97ESREEPTJA8EWE0CN1). Временный вспомогательный инструмент аудита baselines удалён после использования, дерево чистое.
created_at: 2026-12-25T15:21:39.191449912Z
updated_at: 2026-12-26T11:28:36.656358502Z
completed_at: 2026-12-26T11:28:36.656358502Z
reopened_at: null
deleted_at: null
---

## Что сделать

Изменение вида форм затрагивает наблюдаемое поведение TUI:

- Определить затронутые UX-сценарии/baselines (`.tasking/ux/baselines`) по правилам AGENTS.md.
- Перезапустить затронутые сценарии через tasking_ux_replay и обновить их baselines через tasking_ux_save_baseline из свежего завершённого прогона.
- Перезаписать затронутые tape/GIF (docs/images/*.tape → vhs) по правилу Interface demo GIF; проверить ссылки в README.md и главах docs.

## Проверки

Все затронутые baselines актуальны; tape проигрываются vhs без сбоев; ссылки на gif в markdown валидны.

## Критерий готовности

Регрессионный детектор UX baselines не даёт ложных диффов по изменённым формам; зависит от SUB-01MAPWNQV16M108VSXCGDK8MVW и SUB-01MAPWNZ9NEPXAH8Q1CE4Q923B.
