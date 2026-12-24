---
schema: 1
id: TSK-01MA4QAG6H4S7FWABSGDJ3T3C8
kind: task
title: Сценарий списка связанных документов
priority: 630
parent: STO-01MA4Q5N0KHTZHPJ2H5GPNNJ63
result: 'Добавлен `.tasking/ux/scenarios/documents-list-empty.yaml` (version 1): 6 entities всех kind + Empty task и 6 fixture documents, включая Research/Specification на одной task. Цель покрывает o для каждого kind, только связанные документы, стабильные DOC- ID и порядок, Markdown Preview, Enter, empty state и Esc document → list → tree с исходным выбором. 12 criteria проверяют списки всех kind, оба task documents, Unicode Preview, открытие, empty state, оба возврата и entity_count=6. Для этого реализован BUG-01MAMVA0BGBJVWQ6ZVR0WV0EVS (commit ca996c2): linked documents в fixtures. Актуальный StartUXDriver в тестах ресурсов загружает сценарий на 120x40/80x24; tasking_validate valid=true. Код: commit 9d1da44 Add linked documents UX scenario.'
created_at: 2026-12-18T14:01:32.625081755Z
updated_at: 2026-12-24T20:30:06.1415531Z
completed_at: 2026-12-24T20:27:35.2670085Z
reopened_at: null
deleted_at: null
---

Добавить `documents-list-empty`: для каждого kind через `o` открыть только документы выбранной сущности в стабильном порядке, проверить Preview и Enter. Для сущности без документов показать понятное пустое состояние; Esc последовательно возвращает document → list → tree с исходным выбором.
