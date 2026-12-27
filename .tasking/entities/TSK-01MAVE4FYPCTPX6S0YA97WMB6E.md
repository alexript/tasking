---
schema: 1
id: TSK-01MAVE4FYPCTPX6S0YA97WMB6E
kind: task
title: Поиск определений и hook-точек
priority: 20
parent: STO-01MARJ6ZVV3N3W93GP5PESTDFH
depends_on:
    - TSK-01MAVE4FMTM2VT7Z0M4N3HX6HB
result: 'Добавлен Service.SearchLogicDefinitions: case-insensitive поиск по именам top-level defn/def/defmac и hook-точек без комментариев и использований, с точной строкой и колонкой определения в детерминированном порядке. На экране поиска Ctrl+D переключает режим только определений; Enter открывает viewer/editor на строке формы. Добавлены сервисные и SimulationScreen-тесты, локализованный footer во всех 9 локалях (localetl validate OK), обновлена docs/business-logic.md. Коммит bb3575c (`feat(logic): search definitions and hook points`). Полные go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84.6%.'
created_at: 2026-12-27T09:43:30.518304282Z
updated_at: 2026-12-27T20:40:12.751290944Z
completed_at: 2026-12-27T20:40:12.751290944Z
reopened_at: null
deleted_at: null
---

Поиск по именам определений и hook-точек с переходом к определению. Часть истории STO-01MARJ6ZVV3N3W93GP5PESTDFH.
