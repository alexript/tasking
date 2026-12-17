---
schema: 1
id: TSK-01MA0JWC8DESWNY1856K72DPKJ
kind: task
title: Синхронизировать completed_at предков при жизненном цикле потомков
priority: 25
parent: STO-01MA0JS0HMXS1A6CCWCXNXVNJ4
created_at: 2026-12-16T23:26:57.805566Z
updated_at: 2026-12-17T08:36:50.967540372Z
completed_at: 2026-12-17T08:36:50.967540372Z
deleted_at: null
---

domain/status.go:134-145 Reopen очищает completed_at только своей сущности; единственное CompletedAt = nil в репозитории — status.go:142. Service.Reopen пишет один файл (service.go:213-220). Вычисляемое состояние предков пересчитывается корректно, но сохранённый маркер остаётся: задача, завершённая вручную без детей, затем получившая потомка (создание под завершённым родителем разрешено — service.go:95), хранит completed_at при open/ready/blocked. Следствия: tasking_get возвращает противоречивый payload; фильтр Completed (query/filter.go:82-86) включает незавершённые; TUI предлагает Reopen для фактически незавершённой (tui/lifecycle.go:54). Также заметка: TSK-01MA07999JBAVTDTN3M8H93KBV в .tasking имеет completed_at: null при завершённых подзадачах (вычисляемый done) — маркер контейнера не проставляется. Определить политику каскадной синхронизации маркеров (проставлять/очищать completed_at предков при Complete/Reopen/Create/Move) и добавить тесты противоречивых состояний.
