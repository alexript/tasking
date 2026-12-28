---
schema: 1
id: SUB-01MAWK1QY0VZFS35R6A9X4VZBW
kind: subtask
title: Read-only экран diff с подсветкой и навигацией
priority: 30
parent: TSK-01MAVE4CZZE0XE5FSFTYVMN83S
depends_on:
    - SUB-01MAWK1QY0VZFS35R6A7DY84JP
result: 'Добавлен read-only logic-diff экран: x открывает сравнение активного файла, начальная пара зависит от слоя (project → personal/project); p циклит все 3 пары, d циклит whole file/каждое определение, n/N переходит между изменениями. Добавленные/удалённые строки используют Accent/Error, контекст PrimaryTextColor; пустой diff показывает локализованный placeholder. Повторное открытие сохраняет returnMode. Добавлены SimulationScreen-тесты, все 9 локалей, docs и logic.tape. Коммит a3fc640 (`feat(tui): add layered logic diff screen`). Полные go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84.6%.'
created_at: 2026-12-27T20:28:37.696240846Z
updated_at: 2026-12-28T01:11:46.243075167Z
completed_at: 2026-12-28T01:11:46.243075167Z
reopened_at: null
deleted_at: null
---

Добавить экран сравнения выбранного файла/определения между парами слоёв: выбор пары, согласованная с темой подсветка различий, переходы между ними, локализация и тесты через tcell.SimulationScreen.

<!-- tasking-decompose:fingerprint=37e7f675b383b0ff24e04b62a39e75643aceb7a6c76842e24ef0f686bc03fbd5:index=1 -->
