---
schema: 1
id: TSK-01MA4Q94VEGJ32JTNYWMYBC28A
kind: task
title: Сценарий ошибок зависимостей
priority: 620
parent: STO-01MA4Q5MSAED2VSSC8QDD33X6T
result: 'Добавлен `.tasking/ux/scenarios/dependencies-validation.yaml` (version 1): 8 entities с Work/Existing/Direct/Chain и Done/Deleted candidates. Цель покрывает self-reference, прямой и транзитивный цикл с `Error:` и открытым editor, сохранение прежних и новых валидных связей, запрет зависимостей для epic/story и проверку done/deleted candidate policy. 10 criteria проверяют ошибки, восстановление Candidates, сохранение Existing/Direct/Chain, возврат focus в main tree и entity_count=8. Smoke `UXS-01MAMSGKDCKDHF17F9G3C07Q5C` успешно загрузил fixture и все criteria; корректный finish сохранил `RPT-01MAMSGKDCKDHF17F9G3C07Q5C` без действий. Тесты UX ресурсов на обоих размерах и tasking_validate проходят. Код: commit fe619e6 Add dependency validation UX scenario.'
created_at: 2026-12-18T14:00:48.238802266Z
updated_at: 2026-12-24T19:48:34.5203775Z
completed_at: 2026-12-24T19:48:34.5203775Z
reopened_at: null
deleted_at: null
---

Добавить `dependencies-validation`: self-reference и прямой/транзитивный цикл отклоняются с понятным `Error:`; форма остаётся доступной для исправления, прежние связи не меняются. Проверить запрет зависимостей для epic/story и исключение завершённых/удалённых кандидатов согласно UI.
