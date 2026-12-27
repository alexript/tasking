---
schema: 1
id: TSK-01MAVE2QBE3RPD81BG8KTMCQWC
kind: task
title: Разрешение конфликтов имён между слоями
priority: 20
parent: STO-01MAPSTZ0XH4H6RVS6Y7QB1MK9
depends_on:
    - TSK-01MAVE2Q0AHV0EEEYS0KQ22CGT
result: 'Зафиксированы детерминированные правила разрешения имён: built-in→personal→project, файлы по имени, определения сверху вниз, последняя форма выигрывает. Добавлены тесты трёхслойного конфликта, personal при пустом project, built-in fallback при пустых верхних слоях, конфликтов между файлами и повторных определений в одном файле. docs/business-logic.md явно описывает отсутствующие/пустые слои и отсутствие имени в верхнем слое; также исправлена пометка редактируемости project. Коммит fa1260b (`test(logic): pin layered definition resolution`). Полные go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84.6%.'
created_at: 2026-12-27T09:42:32.558048394Z
updated_at: 2026-12-27T20:28:10.352757689Z
completed_at: 2026-12-27T20:28:10.352757689Z
reopened_at: null
deleted_at: null
---

Детерминированные и документированные правила разрешения конфликтов имён определений между слоями (built-in/personal/project). Предсказуемое поведение при отсутствии определения в верхнем слое и при пустых слоях. Тесты на конфликты и fallback. Часть истории STO-01MAPSTZ0XH4H6RVS6Y7QB1MK9.
