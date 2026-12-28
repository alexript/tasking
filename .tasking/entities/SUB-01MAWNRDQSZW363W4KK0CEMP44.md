---
schema: 1
id: SUB-01MAWNRDQSZW363W4KK0CEMP44
kind: subtask
title: Переход к определению из использования в исходниках
priority: 30
parent: TSK-01MAVE66B772DE6GE95QTDYWGK
depends_on:
    - SUB-01MAWNRDQSZW363W4KJZZXBMAG
result: 'Добавлено go-to-definition по g в viewer/editor: символ под курсором или первый вызов на видимой строке разрешается через LogicDefinitionByName в активный winning origin с открытием layer/file/line. Viewer использует scroll offset, editor — точный курсор; defn/def/defmac пропускаются как declaration keywords. Добавлены helper/viewer/editor тесты, docs и logic.tape. Коммит f6cdab3 (`feat(tui): go to active logic definitions`). Полные go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84.5%.'
created_at: 2026-12-27T21:15:58.073348856Z
updated_at: 2026-12-28T01:31:37.133152711Z
completed_at: 2026-12-28T01:31:37.133152711Z
reopened_at: null
deleted_at: null
---

Добавить go-to-definition по символу под курсором в viewer/editor с выбором активного слоя для hook-точек и определений, отображением источника, горячей клавишей, документацией и SimulationScreen-тестами.

<!-- tasking-decompose:fingerprint=f3a91e0d8c6958e53475012296d2c1339eb6080d021dfac416a27832a413f0c7:index=1 -->
