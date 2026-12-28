---
schema: 1
id: SUB-01MAXZYD96Q9YG7542J0Z6Q8T7
kind: subtask
title: Единообразная прокрутка TextArea остальных форм
priority: 30
parent: TSK-01MAPR05HCX0CKBRJKKQJGDSSQ
depends_on:
    - SUB-01MAXZYD96Q9YG7542HX02F647
result: 'Общий scrollableTextArea применён к Settings (Agents/Keys/GitTemplates), agent editor args/env, fixture description, criteria description, persona description/experience/goal input, scenario goal, regression plan description, regression case preconditions/steps/expected, resource editor и regression run summary. Все производственные SetText в этих формах используют cursorAtTheEnd=false. `acceptsRuneInput` распознаёт обёртку, поэтому руны остаются вводом, а q не перехватывается. Специализированный logic editor с SetWrap(false) не изменён. Табличный SimulationScreen тест покрывает 16 полей на 120×40/80×24: начальный cursor/offset, scrollbar для длинного текста, 10 PgDn и formItemUXControl value. Для Settings Keys/GitTemplates при нулевой ширине на 80×24 проверено отсутствие scrollbar. Существующие тесты всех затронутых форм проходят. Коммит cd39053 (`feat(tui): share scrollable text areas across forms`). Полные go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84.7%.'
created_at: 2026-12-28T09:33:14.406518912Z
updated_at: 2026-12-28T10:20:22.168288205Z
completed_at: 2026-12-28T10:20:22.168288205Z
reopened_at: null
deleted_at: null
---

Применить начальную позицию и reusable scrollbar к criteria, fixture, persona/scenario, Agents env/args и agent-editor где применимо; добавить табличные тесты и проверить control_id/UX snapshots.

<!-- tasking-decompose:fingerprint=07e6dfdf93e2faf6c379d8ffe0e241287910c762d91f419ce78bb3e18feb7df9:index=1 -->
