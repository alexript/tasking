---
schema: 1
id: TSK-01MA4QTE6TY6T50FYR38G2JCCR
kind: task
title: Персона руководителя отдела разработки
priority: 600
parent: STO-01MA4QRQ9B518MNB80GQ8XPBQV
result: 'Добавлена `.tasking/ux/personas/engineering-manager.yaml` (version 1): приоритет critical workflows/release blockers/data loss/regressions, воспроизводимость, масштаб влияния, число действий и качество диагностики, severity по наблюдаемому ущербу, workarounds и критерии повторной проверки, отсутствие обязательной находки при успешном сценарии. Smoke `UXS-01MAMNRXMJS9ZB9ZZ8Y0TTWDF7`: персона загружена для change-theme при 120x40, получены initial snapshot и полный список из 4 criteria, корректный finish сохранил `RPT-01MAMNRXMJS9ZB9ZZ8Y0TTWDF7` без действий и выдуманных находок (goal_achieved=false намеренно для smoke). `tasking_validate`: valid=true. Код: commit cfe2566 Add engineering manager UX persona.'
created_at: 2026-12-18T14:10:14.874452582Z
updated_at: 2026-12-24T18:43:00.906121Z
completed_at: 2026-12-24T18:43:00.906121Z
reopened_at: null
deleted_at: null
---

Добавить `.tasking/ux/personas/engineering-manager.yaml`. Цели: приоритизировать критические рабочие пути, блокеры выпуска, потерю данных и регрессии; оценивать воспроизводимость, масштаб влияния, число действий и качество диагностики. Назначать severity по наблюдаемому ущербу, фиксировать обходные пути и критерии повторной проверки, не требуя находку при успешном сценарии. Выполнить smoke-запуск с полным списком criteria и finish.
