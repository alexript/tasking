---
schema: 1
id: TSK-01MA4RM3V7T4GFJVWN6GWHFZHC
kind: task
title: Хранение и обратный индекс related_to
priority: 100
parent: STO-01MA4RJTS3MTK7MBNKYRBBKZN6
created_at: 2026-12-18T14:24:16.23171333Z
updated_at: 2026-12-18T15:19:08.435498337Z
completed_at: null
deleted_at: null
---

Добавить опциональное `related_to` в Markdown front matter с явным решением schema version/миграции и чтением старых файлов. Хранить каждую пару один раз в каноническом порядке ID, обратные ссылки вычислять и восстанавливать из rebuildable index; сериализация сортирует и дедуплицирует ID, строгий parser отклоняет malformed/self/unknown/duplicate связи.
