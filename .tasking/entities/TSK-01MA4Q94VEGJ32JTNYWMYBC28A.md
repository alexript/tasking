---
schema: 1
id: TSK-01MA4Q94VEGJ32JTNYWMYBC28A
kind: task
title: Сценарий ошибок зависимостей
priority: 620
parent: STO-01MA4Q5MSAED2VSSC8QDD33X6T
created_at: 2026-12-18T14:00:48.238802266Z
updated_at: 2026-12-18T15:22:38.503192977Z
completed_at: null
deleted_at: null
---

Добавить `dependencies-validation`: self-reference и прямой/транзитивный цикл отклоняются с понятным `Error:`; форма остаётся доступной для исправления, прежние связи не меняются. Проверить запрет зависимостей для epic/story и исключение завершённых/удалённых кандидатов согласно UI.
