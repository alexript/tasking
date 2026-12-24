---
schema: 1
id: TSK-01MA4QD6VAHG3DYZAKGPHPKSPY
kind: task
title: Сценарий адаптивности и динамического resize
priority: 650
parent: STO-01MA4Q5NBH88AG2A5Y5TV1EF0V
result: 'Добавлен `.tasking/ux/scenarios/responsive-resize.yaml` (version 1): 3 entities с длинными Unicode titles и linked Markdown document. Цель проходит main/search/create form/ready/documents/Settings/Help/ACP на 120x40/80x24 и динамически меняет размер при активном вводе; проверяет active control/cursor/focus/wrapping/overlap/stale content, сохранение текста и выход при обрезанном footer. 11 criteria покрывают каждый экран, cursor, возврат и entity/document preservation. Актуальный StartUXDriver загружает fixture на обоих размерах; tasking_validate valid=true. Код: commit 90340e6 Add responsive resize UX scenario.'
created_at: 2026-12-18T14:03:01.35461579Z
updated_at: 2026-12-24T21:19:21.4602844Z
completed_at: 2026-12-24T21:19:21.4602844Z
reopened_at: null
deleted_at: null
---

Добавить `responsive-resize`: пройти main, search, form, ready, documents, settings и ACP на 120×40 и 80×24, затем менять размер во время работы. Проверить видимость активного control, cursor/focus, переносы, отсутствие наложений и потери введённого текста, доступность выхода при обрезанном footer.
