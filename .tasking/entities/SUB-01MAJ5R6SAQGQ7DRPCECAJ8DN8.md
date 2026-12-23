---
schema: 1
id: SUB-01MAJ5R6SAQGQ7DRPCECAJ8DN8
kind: subtask
title: Форма назначения и перемещения эпиков
priority: 500
parent: TSK-01MA4X7JVPYT7RKY4EKW0HY91G
result: 'Реализовано коммитом 7db6661 (`feat(tui): assign epics to groups`). `M` на epic открывает форму с Ungrouped и активными группами в сохранённом порядке; MoveEpic/UnassignEpic сохраняют ID и parent, повторный выбор не пишет state, Cancel не меняет membership. После сохранения тот же epic выбирается в раскрытой группе. loadTreeGroups игнорирует membership удалённых/отсутствующих эпиков. Help, тема, локализация и README обновлены; 3 ключа добавлены через localetl во все 9 локалей. SimulationScreen-тесты покрывают options, keyboard/mouse Save/Cancel, move/ungroup, ID/parent, reopen selection/expand/order, Help, non-epic availability и phantom/deleted filtering. Полный `go test ./...`, `go vet ./...`, `go build .`, `localetl validate` (9×638), `git diff --check` зелёные; race не поддерживается windows/arm64.'
created_at: 2026-12-23T19:23:49.4187449Z
updated_at: 2026-12-23T19:34:37.001011Z
completed_at: 2026-12-23T19:34:37.001011Z
reopened_at: null
deleted_at: null
---

Добавить выбор группы для эпика со всеми активными группами и «Без группы», клавиатурой и мышью. MoveEpic/UnassignEpic не меняют Epic ID или parent; Cancel не пишет state. Сохранить selection, expand/collapse и порядок после перезапуска, скрыть удалённые эпики и игнорировать phantom membership при внешних изменениях. Добавить Help/README и SimulationScreen-тесты, строки через localetl.

<!-- tasking-decompose:fingerprint=3e1f40b9262fedf96b9437b5994352f3b76d2a73674726e4a119f411a5ace221:index=0 -->
