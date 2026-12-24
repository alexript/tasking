---
schema: 1
id: TSK-01MA4QAG84EJZX772NNTGE8NJ1
kind: task
title: Сценарий чтения Markdown-документа
priority: 630
parent: STO-01MA4Q5N0KHTZHPJ2H5GPNNJ63
result: 'Добавлен `.tasking/ux/scenarios/documents-markdown-view.yaml` (version 1): Reading task между Source/Target story и длинный linked Reading guide с headings/lists/link/table/inline/fenced Go и Unicode. Цель покрывает o + Enter, scrolling/wrapping на 120x40/80x24, syntax highlighting, rename/move с неизменными DOC-ID/entity_id/content, отсутствие документа в tree/search/ready, смену темы и Esc document → list → tree. 14 criteria проверяют все виды контента, Unicode ending, rename/move, документ после них, возврат и entity_count=4. Актуальный StartUXDriver загружает fixture на обоих размерах; tasking_validate valid=true. Код: commit 102bfec Add Markdown document UX scenario.'
created_at: 2026-12-18T14:01:32.676953526Z
updated_at: 2026-12-24T20:33:05.0171857Z
completed_at: 2026-12-24T20:33:05.0171857Z
reopened_at: null
deleted_at: null
---

Добавить `documents-markdown-view`: длинный документ содержит заголовки, списки, таблицы, ссылки и подсвеченный код. Проверить прокрутку, перенос по ширине, Unicode, сохранение DOC-ID и entity_id после rename/move, отсутствие документа в дереве/search/ready и читабельность при смене темы.
