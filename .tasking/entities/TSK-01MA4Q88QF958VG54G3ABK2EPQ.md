---
schema: 1
id: TSK-01MA4Q88QF958VG54G3ABK2EPQ
kind: task
title: Сценарий фильтров по датам
priority: 630
parent: STO-01MA4Q5MNW86XXBD92KH62YM47
result: 'Добавлен `.tasking/ux/scenarios/search-date-filters.yaml` (version 1): 6 entities с детерминированными created_at/updated_at/completed_at и активными записями без completed_at. Цель покрывает inclusive from/to на точных RFC3339 timestamps 2026-01-02T00:00:00Z, 2026-02-01T12:00:00Z и 2026-03-01T00:00:00Z, исключение never-completed из completed range, комбинации диапазонов с kind/priority, Preview, invalid timestamp Error с сохранением остальных полей и прежней выдачи до исправления. 11 criteria покрывают все границы, combined ranges, ошибку и сохранение entities/timestamps. Для этого исправлен BUG-01MAMT0DHQMNH7ACCGGWK5YKGW (commit c68643f): опциональные timestamps в fixtures и RFC3339 validation. Актуальный StartUXDriver в тестах проектных ресурсов успешно загружает сценарий на 120x40 и 80x24; tasking_validate valid=true. Код сценария: commit f95094d Add date filter UX scenario.'
created_at: 2026-12-18T14:00:19.439680435Z
updated_at: 2026-12-24T20:09:11.407898Z
completed_at: 2026-12-24T20:07:08.3047072Z
reopened_at: null
deleted_at: null
---

Добавить `search-date-filters`: created/updated/completed from/to с инклюзивными RFC3339-границами, сущности без completed_at и комбинации диапазонов. Проверить видимую ошибку неверного timestamp, сохранение остальных полей и отсутствие изменения выдачи до исправления.
