---
schema: 1
id: SUB-01MAJ3QG4QK87B66ZPBRHYZQQG
kind: subtask
title: Формы создания и переименования групп
priority: 500
parent: TSK-01MA4X7JNQ3S7AJTRQ5GYBHJNM
result: 'Реализовано коммитом 620cdd8 (`feat(tui): add epic group create and rename forms`). `G` открывает создание, `R` — переименование выбранной группы; rename binding доступен только на group node. Формы используют Service CreateGroup/RenameGroup, поддерживают клавиатуру/мышь, Save/Cancel/Esc, нормализацию и ошибки пустого/дублирующего имени с сохранением ввода. После успеха дерево обновляется и группа выбирается. Help, localization, тема и README обновлены; шесть новых ключей добавлены во все 9 локалей через localetl. SimulationScreen-тесты проверяют рендер, клавиатурные ошибки/отмену/сохранение, Help и mouse Save/Cancel. Полный `go test ./...`, `go vet ./...`, `go build .`, `localetl validate` (9×629) и `git diff --check` зелёные; race не поддерживается windows/arm64.'
created_at: 2026-12-23T18:48:29.07932Z
updated_at: 2026-12-23T19:01:38.5283843Z
completed_at: 2026-12-23T19:01:38.5283843Z
reopened_at: null
deleted_at: null
---

Добавить клавиатурно и мышью доступные Create/Rename формы групп с проверкой пустого и дублирующего имени. Cancel не меняет XDG state, ошибки сохраняют введённое имя; после успеха дерево обновляется. Добавить locale-строки только через localetl и SimulationScreen-тесты; показать новые bindings в Help.

<!-- tasking-decompose:fingerprint=b9fc49359838905688f8928dd7b2fa477695beb9d4410c3bde56f91729048300:index=0 -->
