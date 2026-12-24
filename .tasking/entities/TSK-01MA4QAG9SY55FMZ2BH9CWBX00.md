---
schema: 1
id: TSK-01MA4QAG9SY55FMZ2BH9CWBX00
kind: task
title: Сценарий успешной диагностики хранилища
priority: 630
parent: STO-01MA4Q5N0KHTZHPJ2H5GPNNJ63
result: 'Добавлен `.tasking/ux/scenarios/diagnostics-valid.yaml` (version 1): Healthy task и иерархия. Цель покрывает v, метаданные/schema/capabilities и healthy validation без ошибок, повторную проверку r без изменения entities/selection, локальное редактирование в Updated healthy task, повторную Diagnostics/r и Esc с TSK- ID и focus в дереве. 8 criteria проверяют открытие, Storage is valid, повторные проверки до/после edit, обновлённый title, Esc/focus и entity_count=3. Актуальный StartUXDriver в тестах ресурсов загружает сценарий на 120x40/80x24; tasking_validate valid=true. Код: commit 1728a00 Add storage diagnostics UX scenario.'
created_at: 2026-12-18T14:01:32.729357007Z
updated_at: 2026-12-24T20:35:41.8069744Z
completed_at: 2026-12-24T20:35:41.8069744Z
reopened_at: null
deleted_at: null
---

Добавить `diagnostics-valid`: `v` показывает валидное хранилище, метаданные проекта и отсутствие ошибок; `r` повторно валидирует без изменения сущностей. Проверить Esc, выбранную сущность и видимый результат повторной проверки после локального изменения.
