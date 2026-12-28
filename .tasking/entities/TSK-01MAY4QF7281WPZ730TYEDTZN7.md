---
schema: 1
id: TSK-01MAY4QF7281WPZ730TYEDTZN7
kind: task
title: Адаптер буферов и курсора
priority: 4000
parent: STO-01MAY4PMKNEXDJ3DJG82014NH7
depends_on:
    - TSK-01MAY4Q5FCYJTQPNVKPEMAHZKN
    - TSK-01MAY4QEMYVXRBGZRRQVN83AYN
created_at: 2026-12-28T10:56:49.890000719Z
updated_at: 2026-12-28T10:57:08.268060981Z
completed_at: null
reopened_at: null
deleted_at: null
---

Адаптер LogicEditorScreen↔gomacs: содержимое logicBuffer отдаётся в буфер gomacs через get/set hooks (без файлового I/O), dirty-состояние и позиция курсора двусторонне синхронизируются, таб-бар и мультибуферность gomacs согласованы с буферами tasking (переключение вкладок сохраняет курсор каждого буфера).
