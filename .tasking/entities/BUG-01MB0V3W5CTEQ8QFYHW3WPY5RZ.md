---
schema: 1
id: BUG-01MB0V3W5CTEQ8QFYHW3WPY5RZ
kind: bug
title: Replay клика с coarse control_id теряет записанную точку (привязка к центру примитива + SetFocus)
priority: 40
parent: TSK-01MB0V3HX253NQXB0NM7VRA72F
related_to:
    - BUG-01MB3KKRJKDKQ9M51Z4PCSMS0V
    - BUG-01MB3KRBP2K3B4BQ3S2K44K11C
    - TSK-01MB0V3HX253NQXB0NM7VRA72F
created_at: 2026-12-29T12:06:33.900984752Z
updated_at: 2026-12-30T14:27:07.782888011Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Наблюдаемое поведение (агент, 2026-12-29, форензика replay search-entity-filters)

Записанный шаг клика по полю «Parent ID» на экране поиска хранит coarse control_id `search.filters` (hit-testing при записи разрешает клик по конкретному полю в ЦЕЛИКОВУЮ форму-панель) и координаты точки (42,4). При replay injectClick (internal/tui/ux_input.go:42-77) резолвит контрол и привязывает клик к ЦЕНТРУ примитива (ux_input.go:112: `return x + width/2, y + height/2`), а также делает `Application.SetFocus(primitive)` до клика. Для контрола «вся форма» центром оказывается произвольная строка формы (в текущей — поле «Updated from (RFC3339)»): записанная точка клика теряется, текст «Parent ID» попадает в поле даты («Invalid updated date range: … must be an RFC3339 timestamp»), фильтр не применяется — критерий parent_filter сценария search-entity-filters дивергирует при replay (baseline RPT-01MB0P80J6DE7FKEY4M2XP9QEG, replay RPT-01MB0T83KEA6E6PY9GW6M6XP6Q). Дивергенция воспроизводится на чистом HEAD — изменение рендеринга форм (BUG-01MAYKSRVTRA6R81QZE98CKK6E) ни при чём: before-снимки шагов расходятся только разделителем, координаты и control_id идентичны.

До появления адаптера search.filters (и, вероятно, других coarse-контролов) controlCenter возвращал ошибку «unknown UX control», и replay уходил в fallback на записанные координаты — попадание было точным. Механизм изменился после записи baseline — записанные ранее отчёты реплеятся неверно.

## Требуемое поведение (направление, решить при выполнении)

- Клик с coarse control_id (панель/форма) не должен терять записанную точку: варианты — (а) при резолве control_id кликать по записанным координатам, если точка внутри текущих Bounds контрола, а центр использовать только при сдвиге вёрстки; (б) хранить/резолвить более мелкие контролы (поля форм) при hit-testing; (в) не делать SetFocus(primitive) стороной от клика, либо делать это только для fine-контролов. Решение и компромиссы зафиксировать в result.
- Сохранить текущее поведение для fine-контролов (entity-form.save и т.п.) и fallback при несуществующем контроле (9c99b3d).

## Проверки

- e2e/SimulationScreen: recorded-клик по полю внутри coarse-контрола реплеится в ту же точку при неизменившейся вёрстке; при сдвиге вёрстки — в актуальную позицию контрола; SetFocus не ломает открытые DropDown-списки.
- Replay baseline search-entity-filters после перезаписи (TSK-01MB0V3HX253NQXB0NM7VRA72F) без дивергенций.
- Стандартные: gofmt, go test ./..., go test -race ./..., go vet ./..., go build .

## Влияние

Среднее-высокое для UX-инфраструктуры: старые отчёты с кликами по coarse-контролам нереплеизуемы, compare даёт ложные дивергенции; на found-критерии влияет побочный SetFocus.
