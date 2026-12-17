---
schema: 1
id: TSK-01MA25V5S7MGYSASKK6KGFS41H
kind: task
title: Сохранять UX-запуски и отчёты в XDG state
priority: 13
parent: STO-01MA25S2PN1CT4S1T3ND4A9132
created_at: 2026-12-17T14:17:35.783251927Z
updated_at: 2026-12-17T16:18:23.453144671Z
completed_at: 2026-12-17T16:18:23.453144671Z
deleted_at: null
---

Реализовать internal/ux/store.go и при необходимости расширить internal/state функцией каталога UX-запусков проекта. Сохранять report.json, report.md, steps.jsonl и снимки экранов в <project-state>/ux/runs/<report-id>.

Использовать атомарную запись проекта, стабильный порядок данных и безопасные идентификаторы путей. Baselines записываются в .tasking/ux только отдельной явной операцией.

## Критерии готовности
- Полный запуск можно повторно загрузить из XDG state.
- Создание и чтение отчёта не изменяет исходные entities и конфигурацию.
- Тесты покрывают round-trip, повреждённые данные, повторное сохранение и очистку временных файлов.
