---
schema: 1
id: TSK-01MA4RMWK5A5N0JZFQK1MR63TF
kind: task
title: Query FindSimilar и производительность
priority: 300
parent: STO-01MA4RJTZ9EQ1N22NKQHZVTF7V
created_at: 2026-12-18T14:24:41.573016919Z
updated_at: 2026-12-18T15:19:08.802522251Z
completed_at: null
deleted_at: null
---

Вынести поиск в query/application service поверх актуального derived index без записи в Markdown. Обеспечить корректное обновление после create/update/move/delete/restore/external watcher, ограничение candidate scan до ранжирования и предсказуемую стоимость на большом fixture. Добавить fixtures для Unicode, пустых описаний, deleted/done и равных scores.
