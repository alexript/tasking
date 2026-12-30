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
result: |-
    Исправлено и закоммичено: код — коммит `8449aca` (`fix(ux): keep coarse click points and control_id-only targets during replay`), перезаписанный baseline `search-entity-filters` — авто-коммит сервера `efbe010` (source_report_id `RPT-01MB3PM0XVQFKPS0YSMP8YFW3D`). MCP-сервер пересобран и перезапущен на `8449aca` (`server_stale=false`).

    ## Уточнение контекста (хронология)
    Баг записан 29.12 на старом механизме. Позже (30.12 14:49 MSK) коммит `49e4ec5` изменил `rebindRecordedAction`: для кликов С записанными координатами он перепривязывал точку относительным смещением и передавал в `injectClick` координатный клик без `ControlID` (поэтому к моменту взятия `search-entity-filters` уже не уходил в центр). Но два пробела оставались и были подтверждены:
    1. Когда `rebindRecordedAction` не срабатывал (нет `Before`, контрол не найден) или при интерактивном/прямом `driver.Perform` клике с `ControlID`, `injectClick` шёл в `controlCenter` — ВСЕГДА центр примитива + `SetFocus(primitive)` на весь контрол. Для coarse `search.filters` центр формы — произвольное поле, а `SetFocus` на форму мог сбить фокус с открытого DropDown-списка.
    2. `49e4ec5` при этом сломал coordinate-less клики по `control_id` (без X/Y): относительное смещение считалось от `(0,0)` — в реплее получался клик в `(0,0)` с `click: {}` (наш смежный баг `BUG-01MB3KKRJKDKQ9M51Z4PCSMS0V`, тоже закрыт этим фиксом).

    ## Выбранное решение и компромиссы (из предложенных вариантов (а)+(в))
    1. `controlCenter` заменён на `controlClickPoint` (`internal/tui/ux_input.go`):
       - Разделение coarse/fine — по роли контрола: coarse-контейнеры форм имеют `role == "form"` (сейчас это `search.filters` — контейнер `search.Controls`); fine-контролы — все остальные (кнопки `entity-form.save`, поля `entity-form.priority` и т.п.).
       - **Coarse (`role == "form"`)**: если записанная точка задана (`X!=0 || Y!=0`) и попадает внутрь ТЕКУЩИХ `Bounds` контрола — кликаем ровно в записанную точку (точка не теряется). `SetFocus` на контейнер НЕ вызывается — фокус ставит сам mouse-клик в целевое поле, открытый DropDown-список не теряет фокус до клика по пункту.
       - **Fine**: сохранено прежнее поведение — центр текущих Bounds + `SetFocus(primitive)`. Причина, выявленная тестом `TestUXClickPriorityFocusesInput`: `GetRect()` у поля ввода охватывает всю строку (подпись + узкое поле + пустое место справа шириной 116 знакомест), поэтому центр ВСЕЙ строки падает в пустоту справа от узкого `InputField` (`textArea` внутри `InputField` туда не пересылает фокус, и Form уводит фокус на первый элемент). Это ровно предусмотренный в задаче вариант (в) «делать SetFocus только для fine-контролов».
       - Общие проверки видимости/доступности/ошибок (`unknown UX control`, `not visible`, `disabled`) и fallback на записанные координаты при неразрешившемся контроле (`9c99b3d`) сохранены без изменений. Для клика по несуществующему coarse-контролу с координатами fallback тоже неизменен.
    2. `rebindRecordedAction` (`internal/ux/replay.go`): относительное смещение и сброс `ControlID` применяются только если записанная точка действительно внутри `previous.Bounds` (и не `(0,0)`). Тогда при сдвиге вёрстки точка смещается на дельту позиции контрола (`target.Bounds + (point - prev.Bounds)`), и при неизменившейся вёрстке попадает ровно в ту же точку. Coordinate-less клики (`X=0,Y=0`) и клики с точкой вне записанных Bounds возвращают исходный `action` с сохранением `ControlID` — далее `controlClickPoint` использует центр актуального контрола (или центр fine-контрола), а не мусорную точку около `(0,0)`.
       - Компромисс: для coordinate-less кликов coarse-контейнера при сдвиге вёрстки клик идёт в центр контейнера (у записи просто нет точки, лучшее доступное приближение); клики с записанной точкой внутри coarse-контрола при сдвиге переносятся вместе с контролом относительным смещением. Fine-контролы с устаревшими координатами вне своих Bounds продолжают активировать целевой `ControlID` по центру (`TestUXDriverClickBindsControlIDOverStaleCoordinates` зелёный). Вариант мелких hit-test контролов (б) для всех полей формы не потребовался и не расширял дублирование контролов.

    ## Проверки
    - **e2e / SimulationScreen (реальный `UXDriver` на tcell.SimulationScreen, в т.ч. `-race`)**:
      - `internal/tui/ux_click_coarse_test.go` → `TestUXDriverClickCoarseControlUsesRecordedPointInsideBounds`: клик с `ControlID: "search.filters"` и координатами на поле `Parent ID` (точка внутри coarse-контрола, НЕ центр формы) кликает ровно в записанную точку — последующий ввод текста попадает именно в `search.parent`, а `search.query` и `minPriority` остаются пустыми (на старом коде текст уходил в другое поле по центру формы). Плюс проверка fallback в центр при координатах вне Bounds / нулевых.
      - `TestUXDriverClickCoarseControlDoesNotBreakOpenDropDown`: при открытом списке опций `Kind` внутри coarse-контрола `controlClickPoint` не вызывает `SetFocus` и возвращает точное положение строки опции внутри `search.filters` (вне однострочного Rect закрытого дропдауна); реальный клик выбирает ровно ту опцию, на строке которой стояла записанная точка, и закрывает список (фокус не перехвачен формой).
      - Существующие тесты fine/fallback сохранены и зелёные: `TestUXClickPriorityFocusesInput`, `TestUXDriverClickBindsControlIDOverStaleCoordinates` (точка вне Bounds fine-кнопки → активирует Save), `TestUXDriverClickFallsBackToCoordinatesWhenControlMissing` (fallback на координаты при отсутствующем контроле), `TestUXDriverMouseControlClickAndResize` (`control_id` без координат кликает центр дерева и фокусирует его).
      - Юнит-тесты перепривязки: `internal/ux/replay_click_rebind_test.go` — `TestRebindRecordedActionKeepsCoordinateLessControlClick` (coordinate-less `control_id` при неизменённом и сдвинутом `Bounds` сохраняет `ControlID` и нулевые координаты; точка вне `previous.Bounds` не превращается в мусор; точка внутри маппится в новый offset `(50,34)` с очисткой `ControlID`) и прежний `TestRebindRecordedActionMapsControlledClickByRelativeOffset`.
    - **Реальный `tasking_ux_replay` / `tasking_ux_compare` на нестейлом сервере (`server_stale=false`, commit `8449aca`)**:
      - `search-entity-filters`: replay исходного baseline → `RPT-01MB3PM0XVQFKPS0YSMP8YFW3D` (`goal_achieved=true` = source, 16/16 критериев `same=true`, включая `parent_filter` = «Child subtask»). Из этого свежего finished-прогона перезаписан baseline через `tasking_ux_save_baseline` (без `allow_stale_server`). Контрольный replay НОВОГО baseline → `RPT-01MB3PN25SK4PH8K7QAK52PCX3` (`goal_achieved=true`, 16/16 критериев `same=true`). `tasking_ux_compare(search-entity-filters, RPT-01MB3PN25SK4PH8K7QAK52PCX3)` без дивергенций: `new=[]`, `regressed=[]`, `fixed=[]`, `incompatibilities=[]`, `goal_changed=false`, все `delta` = 0.
      - Дополнительно проверены затронутые механикой сценарии: `create-first-task` replay `RPT-01MB3PKY9QSB0B3CEXWR4TCS7C` (`goal=true`, 13/13 `same=true`, compare `goal_changed=false`, `regressed/new=[]`); `find-and-edit-task` replay `RPT-01MB3PKZVXKMVH6QQQTQQGRC4X` (11/11 критериев `same=true`, `compare` чист — больше не застревает на `entity-form`).
    - **Стандартные проверки**: `gofmt`, `go test ./...`, `go test -race ./...`, `go vet ./...`, `go build .` — все прошли (бинарник `./tasking` после проверки удалён). Новых строк l10n нет.

    Примечание для родителя `TSK-01MB0V3HX253NQXB0NM7VRA72F`: baseline `search-entity-filters` теперь перезаписан и replay/compare чист; в рамках родителя осталась вторая его часть — перезапись baseline `trash-restore` (её здесь не трогали).
created_at: 2026-12-29T12:06:33.900984752Z
updated_at: 2026-12-30T14:47:07.684008955Z
completed_at: 2026-12-30T14:47:07.684008955Z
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
