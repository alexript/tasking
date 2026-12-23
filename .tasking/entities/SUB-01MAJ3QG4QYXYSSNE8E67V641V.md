---
schema: 1
id: SUB-01MAJ3QG4QYXYSSNE8E67V641V
kind: subtask
title: Удаление и восстановление групп
priority: 510
parent: TSK-01MA4X7JNQ3S7AJTRQ5GYBHJNM
depends_on:
    - SUB-01MAJ3QG4QK87B66ZPBRHYZQQG
result: 'Реализовано коммитом 474b991 (`feat(tui): add epic group delete and restore`). `Delete` на group node открывает confirmation с именем и числом назначенных эпиков; на entity сохраняется прежнее подтверждение. Cancel ничего не пишет, ошибка удаления оставляет modal открытым. После Delete дерево обновляется, эпики видны в Ungrouped и первый перемещённый выбирается. `T` открывает отдельный Deleted groups список; r/Enter/mouse восстанавливают группу, Esc закрывает без изменений. Help, локализация и README обновлены; 6 ключей добавлены во все 9 локалей через localetl. SimulationScreen-тесты проверяют confirmation text, keyboard/mouse cancel/confirm/restore, ошибку с сохранением контекста и различие entity/group Delete. Полный `go test ./...`, `go vet ./...`, `go build .`, `localetl validate` (9×635), `git diff --check` зелёные; race не поддерживается windows/arm64.'
created_at: 2026-12-23T18:48:29.07932Z
updated_at: 2026-12-23T19:14:52.3230793Z
completed_at: 2026-12-23T19:14:52.3230793Z
reopened_at: null
deleted_at: null
---

Добавить Delete confirmation с числом затронутых эпиков, немедленное перемещение их в «Без группы» после Delete, отдельный список deleted с Restore. Cancel не меняет state, ошибки сохраняют контекст; Help показывает bindings. Покрыть клавиатуру, мышь и восстановление SimulationScreen-тестами; locale-строки через localetl.

<!-- tasking-decompose:fingerprint=b9fc49359838905688f8928dd7b2fa477695beb9d4410c3bde56f91729048300:index=1 -->
