---
schema: 1
id: TSK-01MA4Q6WNYJ8C1CSJK19GBM1VK
kind: task
title: Сценарий валидации и отмены создания
priority: 600
parent: STO-01MA4Q5MDWXC8THM1SES1WCCV4
created_at: 2026-12-18T13:59:34.334547163Z
updated_at: 2026-12-24T18:35:05.6859616Z
completed_at: 2026-12-24T18:35:05.6859616Z
reopened_at: null
deleted_at: null
---

Добавить `create-validation-and-cancel`: пустой Title и неверный Priority дают видимый `Error:` с сохранением формы; Cancel/Esc не создаёт сущность. Проверить, что UI предлагает только допустимые kind/parent и повторный ввод после ошибки работает.
