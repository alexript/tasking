---
schema: 1
id: BUG-01MAPMJ7MMK0GBX9CA9DMZDWEZ
kind: bug
title: 'Модаль подтверждения удаления: область нажатия Delete перекрывает Cancel — промах подтверждает удаление'
priority: 20
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: "Исправлено. Кнопки Delete и Cancel в модалах подтверждения удаления (сущностей и групп) были смежны и без видимого фона — область нажатия Delete примыкала к Cancel вплотную. Изменения (internal/tui/lifecycle.go, group_lifecycle.go):\n\n- Общий helper App.newConfirmModal: метки кнопок с явным padding (« \U000F01B4 Delete  » / « \U000F073A Cancel  »), видимый фон ContrastBackgroundColor у обеих кнопок (независимо от фокуса), активный стиль как в styleForm.\n- Фокус по умолчанию на Cancel (SetFocus(1)): Enter без навигации отменяет удаление.\n- ConfirmDelete и ConfirmDeleteGroup переведены на helper.\n\nТест TestConfirmDeleteButtonsAreSeparatedAndSafeToClick (internal/tui/navigation_test.go): реальный event loop на SimulationScreen — проверяет зазор между метками кнопок (≥4 ячеек), клик по Cancel закрывает модаль без удаления, Enter с дефолтным фокусом не удаляет, клик по Delete подтверждает удаление. Заодно выяснено, что tview генерирует MouseLeftClick на отпускании кнопки — тест шлёт press+release.\n\nПроверки: gofmt, go vet ./..., go build ., go test ./internal/tui/ ./internal/mcpserver/ — зелёные. Коммит 99fee5a."
created_at: 2026-12-25T12:59:40.052591147Z
updated_at: 2026-12-25T13:17:03.162033744Z
completed_at: 2026-12-25T13:17:03.162033744Z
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
