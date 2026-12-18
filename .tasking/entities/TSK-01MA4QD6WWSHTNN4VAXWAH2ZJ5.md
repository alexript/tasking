---
schema: 1
id: TSK-01MA4QD6WWSHTNN4VAXWAH2ZJ5
kind: task
title: Сценарий внешних изменений и конфликта редактирования
priority: 700
parent: STO-01MA4Q5NBH88AG2A5Y5TV1EF0V
created_at: 2026-12-18T14:03:01.40424523Z
updated_at: 2026-12-18T15:23:10.098333531Z
completed_at: null
deleted_at: null
---

Добавить `external-update-conflict`: управляемое событие harness меняет Markdown сущности и документа вне TUI; дерево, Details, search, ready и documents обновляются. При конфликте версии форма сохраняет введённые данные и показывает ошибку вместо перезаписи, повторное открытие показывает внешнюю версию; watcher не вызывает цикл перерисовки.
