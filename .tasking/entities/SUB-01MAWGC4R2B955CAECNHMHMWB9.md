---
schema: 1
id: SUB-01MAWGC4R2B955CAECNHMHMWB9
kind: subtask
title: Команды копирования в просмотрщике и diff
priority: 40
parent: TSK-01MAVE73Y54DN9S6J7X09032B0
depends_on:
    - SUB-01MAWGC4R2B955CAECNG8M1BRF
result: 'Добавлены команды `c` и `C` для копирования файла и определения из просмотрщика и diff через Service.CopyLogicSource/CopyLogicDefinition. В просмотрщике цель — верхний слой (base→personal, personal→project), определение выбирается через outline или видимую позицию, копия открывается в редакторе. В diff цель — правая сторона пары (включая base→project); после копирования список и diff обновляются. Добавлены localized action labels, статусы, ошибки выбора/отсутствия цели и footer для 9 локалей через localetl (validate OK). TUI-тесты через tcell.SimulationScreen покрывают файл personal→project, определение personal→project из outline, файл base→project и определение base→personal из diff, включая ошибку без выбранного определения. Обновлены docs/business-logic.md, docs/keyboard-controls.md, docs/images/logic.tape и перезаписанный/визуально проверенный logic.gif. Коммит 40569fe (`feat(tui): copy logic sources and definitions from views`). Проверки: go test ./..., go test -race ./..., go vet ./..., go build ., git diff --check; покрытие 84.6% (минимум 60%).'
created_at: 2026-12-27T19:41:52.770704818Z
updated_at: 2026-12-28T07:43:29.577208495Z
completed_at: 2026-12-28T07:43:29.577208495Z
reopened_at: null
deleted_at: null
---

Добавить вызов копирования файла и определения из экранов просмотра и diff, локализованные подсказки/ошибки, горячие клавиши и тесты через tcell.SimulationScreen.

<!-- tasking-decompose:fingerprint=a4a50e86ea28bd04c79eedb7eb5ba1b7c406a8ec3c3a62b3ac71336eb2e1da55:index=2 -->
