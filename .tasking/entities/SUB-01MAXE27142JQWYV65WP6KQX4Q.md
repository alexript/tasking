---
schema: 1
id: SUB-01MAXE27142JQWYV65WP6KQX4Q
kind: subtask
title: Интегрировать back/forward во все экраны логики
priority: 30
parent: TSK-01MAVE674J8TDCNMZXD9EYKA33
depends_on:
    - SUB-01MAXE27142JQWYV65WMGJHSZG
result: 'Alt+Left/Alt+Right подключены к viewer, editor, reference и diagnostics и зарегистрированы как logic.back/logic.forward в help. История сохраняет экран, layer/file, строку viewer/cursor, query reference и layer filter diagnostics; восстановление использует openLogicLocationMode и существующие primitives. visit обновляет текущее место при смене строки/query/filter без нового элемента и не обрезает forward; openLogicLocationMode фиксирует фактическую строку. Добавлены action.logic_back/forward во все 9 локалей через localetl, validate: 830 ключей. SimulationScreen-тест проходит editor→viewer→reference→diagnostics с Back/Forward, восстановлением позиции и границей newest; все TUI-тесты и go test/race/vet/build прошли, покрытие 84,6%. Коммит ca877e2.'
created_at: 2026-12-28T04:20:44.708595391Z
updated_at: 2026-12-28T04:56:55.979165198Z
completed_at: 2026-12-28T04:56:55.979165198Z
reopened_at: null
deleted_at: null
---

Подключить Alt+Left/Alt+Right к viewer, editor, reference и diagnostics с восстановлением экрана и места через существующие primitives; SimulationScreen-тесты переключений и границ истории, регистрация в help.

<!-- tasking-decompose:fingerprint=33a29ae8ff3ef184d348e7ac3df283a9f3714e42c1ae8ed8b537aea53a5fb8a5:index=1 -->
