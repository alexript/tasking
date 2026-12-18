---
schema: 1
id: TSK-01MA4RB3N02QYNHJ5MQ7D42HGX
kind: task
title: Детерминированное обновление baseline
priority: 500
parent: STO-01MA4R6GAKG3XFHEJD1H62EJ9Y
created_at: 2026-12-18T14:19:21.120447415Z
updated_at: 2026-12-18T15:21:43.249174216Z
completed_at: null
deleted_at: null
---

Реализовать обновление выбранного baseline другим report с diff source, versions, criteria, findings и snapshots до подтверждения. Повторное сохранение неизменённого содержимого оставляет JSON и Markdown byte-identical; записи атомарны, hashes проверяются, старые evidence не смешиваются с новым источником, отмена не создаёт файлов.
