---
schema: 1
id: BUG-01MAJ7FW7EF3S97XSHV1PDK08Z
kind: bug
title: Заголовок формы назначения показывает mode.epic-group-form
priority: 510
parent: TSK-01MA4X7JVPYT7RKY4EKW0HY91G
result: 'Исправлено коммитом 33e2dcb (`fix(tui): localize epic group form mode`). Ключ `mode.group-assignment` переименован во фактический `mode.epic-group-form` через localetl во всех 9 локалях, validate проходит (638 ключей). SimulationScreen-тест формы проверяет локализованный Header ` · epic group`, а также реальные DropDown клавиши Down/Home + Enter + Tab + Enter. Полный go test ./..., go vet ./..., go build . и git diff --check зелёные; race не поддерживается windows/arm64.'
created_at: 2026-12-23T19:54:13.6143394Z
updated_at: 2026-12-23T20:01:12.2880447Z
completed_at: 2026-12-23T20:01:12.2880447Z
reopened_at: null
deleted_at: null
---

При проверке кадров демо после открытия `M` заголовок приложения содержит `mode.epic-group-form` вместо локализованного `epic group`.

Причина: ShowEpicGroupAssignment открывает страницу `epic-group-form`, а в коммите 7db6661 добавлен ключ `mode.group-assignment`, который setMode не использует.

Исправление: переименовать ключ через `localetl rename mode.group-assignment mode.epic-group-form` во всех локалях и добавить проверку Header в SimulationScreen-тест формы.
