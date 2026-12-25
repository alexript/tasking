---
schema: 1
id: BUG-01MAPMJ7MMK0GBX9CA9DMZDWEZ
kind: bug
title: 'Модаль подтверждения удаления: область нажатия Delete перекрывает Cancel — промах подтверждает удаление'
priority: 20
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
created_at: 2026-12-25T12:59:40.052591147Z
updated_at: 2026-12-25T12:59:40.052591147Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Проблема

В UX-сессии delete-confirm-cancel (сессия UXS-01MAPMFBKQ0XSPW0XBD3PFFX8F, находка FND-000001, evidence screen-step-000003-after) выявлено: в модальном окне подтверждения удаления («Delete Delete task? / The file will be preserved.») клик в точку (58,21) — визуально между метками Delete и Cancel, с намерением попасть в Cancel — подтвердил удаление. Ветка Delete task + Delete child немедленно исчезла из дерева; область нажатия Delete перекрывает зазор до Cancel.

## Влияние

Промах мимо Cancel в модальном окне деструктивного действия приводит к немедленному удалению ветки с детьми. Soft delete позволяет restore, но в рабочем проекте это лишние действия и стресс; цена ошибки в этом модале максимальна.

## Направление исправления

Добавить явный зазор между Delete и Cancel, визуально разделить области нажатия (например, разнести кнопки по разным сторонам модала) или потребовать фокус перед активацией Delete. Добавить SimulationScreen-тест на геометрию областей нажатия кнопок модала.

## Ссылки

- Находка: FND-000001, сессия UXS-01MAPMFBKQ0XSPW0XBD3PFFX8F, evidence screen-step-000003-after
- Затронутая сущность: TSK-01MAPMFBKJ7FQFJY6TSSXB5GPZ (fixture)
