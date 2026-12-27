---
schema: 1
id: TSK-01MA4WWJRM018VSDS6GJQ785GN
kind: task
title: Реализовать режимы выбора задачи для выполнения
priority: 200
parent: STO-01MA4WVS4TFDVSRC4BJCMM4XZB
result: 'Реализованы work.selection_mode default/bugs-first и CLI --work-selection-mode со всеми слоями и валидацией. Единый query comparator сохраняет default и выводит bug перед task/subtask с прежними tie-breakers; WorkReason содержит selection_mode/group. Service применяет режим к MCP tasking_pick_work, TUI ReadyWork и ACP W; Settings показывает value/source, Apply session/Save, открытый ReadyWork обновляется после session и external config. Добавлены fixtures и real MCP/TUI parity/invalid/determinism tests. README, PLAN, locales и demo tape/GIF обновлены; watcher fixture стабилизирован. Коммит: 7fe8672. go test ./..., go vet ./..., go build ., localetl validate и coverage 83.1% проходят; race недоступен на windows/arm64.'
created_at: 2026-12-18T15:38:47.95655623Z
updated_at: 2026-12-27T17:53:45.042678465Z
completed_at: 2026-12-27T17:53:45.042678465Z
reopened_at: 2026-12-27T17:32:29.498358085Z
deleted_at: null
---

Добавить пользовательский режим выбора готовой работы с сохранением текущего поведения по умолчанию и новым режимом приоритетного выбора багов.

## Режимы

- `default`: текущий детерминированный компаратор PickWork без изменения порядка.
- `bugs-first`: сначала все допустимые bug, затем допустимые task и subtask. Внутри каждой группы сохранить текущий порядок: меньшее числовое priority, больше transitive/direct unblock impact, раньше created_at, лексикографический ID. Task и subtask остаются в общей группе после багов и ранжируются по тем же правилам.

Оба режима используют один набор кандидатов и фильтры: только ready и неудалённые листовые task/subtask/bug с учётом ancestor_id, kinds, limit и exclude_ids. Режим меняет только ранжирование и не меняет readiness, зависимости или сущности.

## Конфигурация и интерфейсы

- Добавить `work.selection_mode` со значением `default` по умолчанию и приоритетом built-in → system XDG → user XDG → project → CLI → session.
- Поддержать выбор и немедленное применение режима в TUI Settings с effective value/source, Apply session и Save; неизвестное значение отклонять с понятной ошибкой без изменения активной конфигурации.
- Применять единый comparator в `tasking_pick_work`, TUI ReadyWork и ACP `W`; в output/details показывать активный mode и объяснение группы/приоритета выбора.
- Повторный запуск при неизменных данных и mode даёт тот же результат; смена mode обновляет список и рекомендацию без перезапуска приложения.

## Проверки

Добавить общие fixtures для default/bugs-first: баги с разными priority, task/subtask с совпадающими и разными impact/created_at/ID, отсутствие багов и пустой список. Проверить все слои конфигурации, invalid mode, MCP/TUI/ACP parity, watcher refresh и отсутствие изменений Markdown при выборе. Обновить README.md и PLAN.md, выполнить стандартные test/race/vet/build/coverage-проверки.
