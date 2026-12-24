---
schema: 1
id: TSK-01MA4Q88JGD2WX83WBZD72ETBX
kind: task
title: Сценарий Unicode fuzzy-поиска
priority: 620
parent: STO-01MA4Q5MNW86XXBD92KH62YM47
result: 'Добавлен `.tasking/ux/scenarios/search-fuzzy-unicode.yaml` (version 1): 6 entities с Russian/English titles, Markdown descriptions, equal-priority result и bug. Цель покрывает непоследовательные пм/HloWrld, фрагменты Markdown, exact-ID query по видимому TSK-/BUG- ID, match highlighting, Preview, приоритет точного ID, детерминированный повторный порядок и открытие результата со стабильным ID. 9 observable criteria проверяют Russian/English результаты, 3 Preview, Results, exact-ID Details и сохранение entity count. Smoke `UXS-01MAMRXMGXJFBE6J19F693DVK8`: fixture загружен с валидными open/ready states, все criteria получены; корректный finish сохранил `RPT-01MAMRXMGXJFBE6J19F693DVK8` без действий. Тесты UX ресурсов на обоих размерах и tasking_validate проходят. Код: commit a291cfb Add Unicode fuzzy search UX scenario.'
created_at: 2026-12-18T14:00:19.280966885Z
updated_at: 2026-12-24T19:38:12.8167769Z
completed_at: 2026-12-24T19:38:12.8167769Z
reopened_at: null
deleted_at: null
---

Добавить `search-fuzzy-unicode`: искать русские и английские названия, ID и фрагменты Markdown-описаний непоследовательными запросами. Проверить подсветку совпадений, Preview, приоритет точного ID и детерминированный порядок равных результатов.
