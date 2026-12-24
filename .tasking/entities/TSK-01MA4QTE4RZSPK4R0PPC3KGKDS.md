---
schema: 1
id: TSK-01MA4QTE4RZSPK4R0PPC3KGKDS
kind: task
title: Персона архитектора проекта
priority: 600
parent: STO-01MA4QRQ9B518MNB80GQ8XPBQV
result: 'Добавлена `.tasking/ux/personas/project-architect.yaml` (version 1): сквозная проверка hierarchy/stable ID/ready/blocked/done/dependencies/soft deletion, configuration scopes/session state/external updates, межэкранные переходы и boundary states, отделение наблюдаемых расхождений от гипотез о реализации. Smoke `UXS-01MAMNMDWF8XFMGGB9206BZFKZ`: персона успешно загружена через `tasking_ux_start` для create-first-task при 80x24, получены initial snapshot и все 13 criteria, корректный finish сохранил `RPT-01MAMNMDWF8XFMGGB9206BZFKZ` без действий и находок (goal_achieved=false намеренно для smoke). `tasking_validate`: valid=true. Код: commit c7f1afd Add project architect UX persona.'
created_at: 2026-12-18T14:10:14.808586345Z
updated_at: 2026-12-24T18:41:35.9434655Z
completed_at: 2026-12-24T18:41:35.9434655Z
reopened_at: null
deleted_at: null
---

Добавить `.tasking/ux/personas/project-architect.yaml`. Цели: проверять сквозную согласованность иерархии, стабильных ID, состояний ready/blocked/done, зависимостей, мягкого удаления, областей конфигурации, session state и внешних обновлений на уровне наблюдаемого UX. Выбирать межэкранные переходы и граничные состояния, отделять видимое расхождение от непроверенной гипотезы о реализации. Проверить загрузку через `tasking_ux_start` на существующем сценарии.
