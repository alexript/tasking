---
schema: 1
id: SUB-01MAHJCAA28E193KBKJJ5N3DK9
kind: subtask
title: 'Экран выполнения: навигация, статусы, заметки'
priority: 500
parent: TSK-01MA4VC5HDY620P37AFHQEPF4Y
created_at: 2026-12-23T13:45:16.866627333Z
updated_at: 2026-12-23T13:45:16.866627333Z
completed_at: null
reopened_at: null
deleted_at: null
---

Из просмотрщика плана клавиша r открывает экран выполнения: поочерёдный проход enabled cases в порядке плана с preconditions, steps и expected; выбор статуса pass/fail/blocked/skipped (p/f/b/s), заметка к результату, переходы next/prev и прямая навигация по списку cases; disabled cases фиксированы skipped и не редактируются. Текущие counts и overall status видны постоянно, Esc с несохранёнными изменениями требует подтверждения, Cancel не меняет state. Запись run не выполняется. Локали en-US и ru-RU через localetl, тесты TUI через SimulationScreen.

<!-- tasking-decompose:fingerprint=5c41c3ec279f272410e8e5e5befc7ad2943af8a5512baf1bc75d51746322f87a:index=0 -->
