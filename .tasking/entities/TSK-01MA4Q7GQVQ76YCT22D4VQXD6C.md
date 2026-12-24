---
schema: 1
id: TSK-01MA4Q7GQVQ76YCT22D4VQXD6C
kind: task
title: Сценарий Markdown в Details
priority: 610
parent: STO-01MA4Q5MJ7KSK88DR509FQZV55
result: 'Добавлен `.tasking/ux/scenarios/details-markdown.yaml` (version 1): Markdown task содержит headings, lists, link, table, inline code, fenced Go и длинную Unicode-строку; добавлена зависимость Dependency target. Цель покрывает rendering и syntax highlighting, прокрутку, wrapping на 120x40/80x24, resize и смену темы без потери текста/связей/фокуса. 11 criteria проверяют каждый вид контента, уникальное окончание Unicode-строки, Depends on, видимость Details и сохранение 4 entities. Smoke `UXS-01MAMRRB9XJG60ZNH76FMBFB7P` на 80x24 успешно загрузил fixture и все criteria; корректный finish сохранил `RPT-01MAMRRB9XJG60ZNH76FMBFB7P` без действий. Тесты ресурсов на обоих размерах и tasking_validate проходят. Код: commit e75d7b4 Add Markdown details UX scenario.'
created_at: 2026-12-18T13:59:54.875316759Z
updated_at: 2026-12-24T19:35:22.4765601Z
completed_at: 2026-12-24T19:35:22.4765601Z
reopened_at: null
deleted_at: null
---

Добавить `details-markdown`: fixture с заголовками, списками, ссылками, таблицей, inline/fenced code и длинными Unicode-строками. Проверить рендеринг, подсветку кода, перенос по ширине, прокрутку и отсутствие потери текста при resize и смене темы.
