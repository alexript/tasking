---
schema: 1
id: TSK-01MA4QD6WWSHTNN4VAXWAH2ZJ5
kind: task
title: Сценарий внешних изменений и конфликта редактирования
priority: 700
parent: STO-01MA4Q5NBH88AG2A5Y5TV1EF0V
result: 'Добавлен `.tasking/ux/scenarios/external-update-conflict.yaml` (version 1): управляемые storage_write обновляют Editing task → External title и linked document с newer updated_at, сохраняя ID/parent. Цель покрывает reload tree/Details/Search/Ready/Documents, version_conflict при Save с сохранением Local draft, повторное открытие external version и отсутствие redraw loop/source writes. 9 criteria проверяют entity/document updates, ошибку, сохранение draft, reopen, search/ready и entity_count=3. `storage_write` теперь разрешает Markdown непосредственно в `.tasking/entities` и `.tasking/documents`; driver test подтверждает обновление document list и Documents snapshot. Документация обновлена. Полные go test/vet/build и tasking_validate проходят; race недоступен на windows/arm64. Код: commit 8b6ebd1 Add external update conflict UX scenario.'
created_at: 2026-12-18T14:03:01.40424523Z
updated_at: 2026-12-24T22:36:15.0109579Z
completed_at: 2026-12-24T22:36:15.0109579Z
reopened_at: null
deleted_at: null
---

Добавить `external-update-conflict`: управляемое событие harness меняет Markdown сущности и документа вне TUI; дерево, Details, search, ready и documents обновляются. При конфликте версии форма сохраняет введённые данные и показывает ошибку вместо перезаписи, повторное открытие показывает внешнюю версию; watcher не вызывает цикл перерисовки.
