---
schema: 1
id: TSK-01MA4RPG7MSP6DP3GV6CFZESE2
kind: task
title: Сквозной stdio MCP сценарий агента
priority: 800
parent: STO-01MA4RJVAM2KD4FRC6PYYXWC3D
created_at: 2026-12-18T14:25:34.452762865Z
updated_at: 2026-12-18T22:36:54.879636188Z
completed_at: 2026-12-18T22:36:54.879636188Z
deleted_at: null
---

Через реальный stdio client к заново собранному бинарнику выполнить tools/list и цепочку create fixture → find_similar → link_related → related с двух сторон → повторный link → unlink → related. Проверить typed schemas, score/reasons, created/removed идемпотентность, ошибки неправильных вызовов и отсутствие логов в stdout.
