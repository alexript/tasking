---
schema: 1
id: TSK-01MA5B2RF2D702N2GMDX2BTHT6
kind: task
title: Разрешение внешних событий по digest, а не по UpdatedAt
priority: 40
parent: STO-01MA5B2BRPAQ9X75RZGPFRD1G8
result: 'Реализовано в коммите b9cd8c8. События watcher''а разрешаются по digest (storage.Version): равенство digest с отслеживаемой версией — игнор, расхождение — применяется содержимое с диска (свежее перечитывание устраняет отставание debounced-снимка и порядок событий); Removed применяется только к отслеживаемым сущностям и только если файл реально отсутствует. s.project.Versions согласованы с диском после каждого применения. Тесты: TestApplyExternalOutOfOrderEntityEventsMatchDisk и TestApplyExternalOutOfOrderDocumentEventsMatchDisk (два события с равными UpdatedAt в произвольном порядке — итог соответствует последней версии на диске), TestApplyExternalStaleRemovalKeepsDiskContent, обновлён TestServiceLifecycle для физического удаления; прогон под race-детектором. Дочерний баг BUG-01MA5B2Z8PETKAYP23ST5HY23R закрыт; PLAN.md и README.md описывают digest-модель.'
created_at: 2026-12-18T19:46:50.466971915Z
updated_at: 2026-12-19T07:23:12.918028981Z
completed_at: 2026-12-19T07:23:09.351381373Z
reopened_at: null
deleted_at: null
---

**Проблема**: `ApplyExternal` сравнивает внешние события watcher'а только по `UpdatedAt` (internal/service/external.go:30): при совпадении меток времени (секунды) возможно применение более старой версии поверх более новой (out-of-order). Плюс fsnotify не гарантирует доставку и порядок событий, поэтому indекс может разойтись с диском без признака ошибки.

**Что сделать**:
- Разрешать конфликты внешних событий по digest файла (`storage.Version`), а не по `UpdatedAt`; при равенстве digest событие игнорируется, при расхождении — применяется содержимое с диска.
- Гарантировать, что `s.project.Versions` остаётся согласованным с диском после любого применения событий.
- Тест: два внешних события по одной сущности в произвольном порядке — итоговый индекс и версии соответствуют последней версии на диске; race-детектор.

**Критерий готовности**: in-memory индекс и версии всегда сводимы с содержимым `.tasking` на диске независимо от порядка и потерь событий watcher'а.
