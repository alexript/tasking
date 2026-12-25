---
schema: 1
id: BUG-01MAPMW4XQQCB84K49XBZRZVB1
kind: bug
title: Trash не показывает дочерние soft-deleted записи удалённой ветки
priority: 30
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: 'Исправлено в internal/tui/lifecycle.go. Refresh корзины теперь строит индекс детей и под корнем с DeletedAt!=nil вложенно (отступами) показывает скрытых потомков с DeletedAt=nil (их скрытость идёт через цепочку родителей, domain.IsHidden). RestoreSelected для такой дочерней записи восстанавливает ближайшего удалённого предка, после чего запись снова видна. Тест TestTrashListsAndRestoresDeletedBranchChildren (SimulationScreen): удаление ветки с сабтаском → trash содержит обе записи, restore дочерней восстанавливает дерево. Проверки: пакет internal/tui, go vet, go build зелёные. Коммит 9e5894b.'
created_at: 2026-12-25T13:05:04.951538758Z
updated_at: 2026-12-25T19:35:45.005769071Z
completed_at: 2026-12-25T19:35:45.005769071Z
reopened_at: null
deleted_at: null
---

## Проблема

В UX-сессии delete-confirm-cancel (сессия UXS-01MAPMFBKQ0XSPW0XBD3PFFX8F, находка FND-000002, evidence screen-step-000020-after) выявлено: экран корзины (t, «Deleted entities») показывает только корневую удалённую запись ветки («task Delete task [deleted]»); дочерние soft-deleted записи (Delete child, SUB-01MAPMFBKJH3XD0SDEDWR7EP4V) в списке не отображаются. Записи при этом физически сохранены и восстанавливаются вместе с родителем (restore проверен на шаге 5 той же сессии).

## Влияние

Пользователь не видит, что дочерние записи сохранены, и не может восстановить или проверить их отдельно от родителя. Критерий сценария trash_preserves_child не выполняется. Прозрачность soft deletion снижена.

## Направление исправления

Показывать в trash удалённые дочерние записи (вложенно под родителем или плоским списком с пометкой родителя) либо индикатор «+N дочерних записей» у записи ветки. Добавить SimulationScreen-тест: удаление ветки с ребёнком → trash содержит обе записи.

## Ссылки

- Находка: FND-000002, сессия UXS-01MAPMFBKQ0XSPW0XBD3PFFX8F, evidence screen-step-000020-after
- Отчёт: RPT-01MAPMFBKQ0XSPW0XBD3PFFX8F
