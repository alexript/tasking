---
schema: 1
id: SUB-01MAMYTDNJP6XPYPZW17KJ4SWQ
kind: subtask
title: Добавить diagnostics-invalid-recovery
priority: 700
parent: TSK-01MA4QAGBT6XZ915E8NN20EM08
depends_on:
    - SUB-01MAMYTDNJBRQT10ZQT0YMTX67
result: 'Добавлен `.tasking/ux/scenarios/diagnostics-invalid-recovery.yaml` (version 1): fixture с 4 original entities и fixed timestamps; управляемые storage_write actions создают отдельные parse, invalid_parent, missing_dependency, invalid_filename для duplicate ID и dependency_cycle варианты. Каждый вариант требует Diagnostics с конкретным кодом, замену damaged Markdown на valid canonical content и r до Storage is valid. 12 criteria покрывают ошибки, recovery каждого варианта, Esc с исходным TSK-/focus и сохранение original records. Используется harness из commit b233d60, без прямых TUI internals. Актуальный StartUXDriver загружает fixture на 120x40/80x24; tasking_validate valid=true. Код: commit 183b9de Add diagnostics recovery UX scenario.'
created_at: 2026-12-24T21:20:25.2660989Z
updated_at: 2026-12-24T21:40:16.0176741Z
completed_at: 2026-12-24T21:40:16.0176741Z
reopened_at: null
deleted_at: null
---

Создать сценарий с вариантами malformed Markdown, invalid parent/dependency, duplicate ID и cycle. Проверить конкретные ошибки, сохранность Diagnostics, управляемое исправление и r до valid состояния.

<!-- tasking-decompose:fingerprint=cf89a74daceb54d00ca3dcb43cb04a3a8735af82b299d8675e14d59280d2d1bf:index=1 -->
