---
schema: 1
id: BUG-01MB0V42XG43AJ7TNR87AM5CJ3
kind: bug
title: Дропдауны без явного SetCurrentOption показывают пустое значение до первого выбора
priority: 40
parent: TSK-01MACYZ4H5GPB0MXWVZ45E57T5
result: |-
    Исправлено и закоммичено: код и тест — коммит `853deee` (`fix(tui): show default option in dropdowns on first render`), перезаписанные GIF — коммит с перезаписью `settings.gif`/`demo.gif`/`entity-lifecycle.gif`. MCP-сервер пересобран и перезапущен на `853deee` (`server_stale=false`).

    ## Аудит дропдаунов и выбранное решение
    Выбран вариант с явным `SetCurrentOption` для дропдаунов, у которых опция по умолчанию существует в списке (`all`/`none`/default), а не общий `noSelection`-текст. Обоснование и компромиссы:
    - У дропдауна с `currentOption = -1` `tview` рисует `noSelection` (у нас пустая строка), хотя по факту фильтр/форма работает со значением по умолчанию. Установка реального индекса 0 синхронизирует и видимый текст, и `GetCurrentOption()` (индекс и текст), и `ControlSnapshot.value` в UX-адаптерах (`formItemUXControl` отдаёт текст текущей опции).
    - Общий `noSelection` не подходит: одно и то же пустое `noSelection` используется разными дропдаунами с разным смыслом дефолта (`all`, `none`, `default` или осознанный «не выбрано»). Для пустых списков опций (`len(options)==0`) пустое поле остаётся корректным.

    Какие дропдауны получили начальный выбор (все — без новых строк l10n, используют уже существующие локализованные подписи опций):
    1. **Поиск** (`internal/tui/search.go`, `configureFilters`): `kind`, `state`, `hasChildren` получают `SetCurrentOption(0)` (опция 0 — локализованное `all`, как у `group`/`sort` рядом). Фильтрация НЕ меняется: код строит фильтр только при `index > 0`, поэтому `index == 0` даёт те же пустые `Filter.Kinds`/`Filter.States`/`HasChildren == nil`, что и прежний `index == -1`. Индикатор `▼`/Nerd-иконки и ширина поля не тронуты (позиция индикатора — механизм закрытого `BUG-01MAYNGZ4Y1Q9VW1M3B113Q3WN`, все его тесты проходят).
    2. **Настройки** (`internal/tui/settings.go`): `Scope` в `configureGeneral` — `.SetCurrentOption(0)` (`user`, локализованная подпись `tui.scope_user`; логика проверяет `scope == 1` для project, поэтому 0 и -1 равнозначны; при повторном `localize()` уже есть `max(scopeIndex, 0)`). `ResetKey` в `configureKeys` — `.SetCurrentOption(0)` (`theme`, первая из `settingsResetKeys`; кнопка Reset активируется только явным нажатием пользователя). Остальные дропдауны настроек (`Locale`, `Theme`, `NerdFont`, `WorkSelectionMode`, `GitTemplateOperation`, `AgentsList`) уже получали `SetCurrentOption` при инициализации — подтверждено тестом.
    3. **Форма фикстуры** (`internal/tui/fixture_form.go`): `kind` после `SetOptions` — `max(kindOption, 0)` (при первом рендере 0 = `epic`, при повторном вызове/смене локали сохраняет выбранную опцию, а не сбрасывает её); `state` в `stateOptions()` — `max(index, 0)` (опция 0 = `fixture_state_default`, которая соответствует `stateValues[0] == ""` — то же доменное значение, что и прежний -1). `parent` уже выставлялся в `refreshParentOptions`. Ранее при непустой фикстуре `prepareNew` вообще не задавал `kind`, оставляя `currentOption = -1` — теперь закрыто и в конструкторе.
    4. **Форма критериев** (`internal/tui/criteria_form.go`): `setTriStateOptions` теперь ставит `max(index, 0)` после `SetOptions` для `cursor`, `stateDirty`, `stateBusy`, `statusLevel` (опция 0 = `fixture_state_default`, соответствует пустому значению `triStateValues[0] == ""` — семантика `selectedTriState` и чтения `statusLevel` для индекса 0 та же, что и для -1). `load`/`prepareNew` по-прежнему выставляют конкретные значения позже.
    5. **Форма сущности** (`internal/tui/forms.go`): `kind` уже задавался в `ShowCreate`/`ShowEdit`, `parent` — в `refreshParentOptions` при наличии кандидатов; но для `kind == epic` ставилась ветка с единственной опцией `tui.none` БЕЗ `SetCurrentOption(0)` — добавлено `SetCurrentOption(0)` (теперь для epic видно `none`, `f.parentID` остаётся `""`; проверка `parentIndex < len(f.parentIDs)` при пустом `parentIDs` безопасна).
    - Остальные проверенные дропдауны уже имели корректный начальный выбор: `group_assignment` (`Group` с `selected`), `logic_create_form` (`layer`, `template` с 0), `AgentsList` (0 в `agent_settings.go`).

    ## Success criteria и версии сценариев
    Проверены все сценарии с дропдаунами поиска/настроек (`search-entity-filters`, `search-group-sort`, `search-date-filters`, `change-theme`, `settings-display`, `settings-sources-defaults`):
    - Критерии `settings.scope` ожидают `"project"` или `"user"` (начальный `user` совпадает с `expected: user` и не мешает выбору `project`), `settings.reset-key` ожидают `"theme"`/`"search.limit"`/`"default_priority"`/`"search.sort"` после действий пользователя — ни один критерий НЕ ожидает пустого значения `""`.
    - Поэтому тексты критериев и версии `version` сценариев НЕ менялись — повышение версии сценариев не требуется.

    ## Проверки
    1. **tcell.SimulationScreen 120×40 и 80×24**: новый табличный тест `TestDropDownsShowInitialValueOnFirstRender` (`internal/tui/dropdown_initial_test.go`, в коммите `853deee`) проходит на обоих размерах. Он открывает search, settings, entity-form (task и epic), epic group assignment, logic create и формы fixture/criteria, проверяет для каждого дропдауна с опциями: индекс `>= 0` и непустой текст выбранной опции, а также видимость текста на отрисованном экране для полей с достаточной шириной области ввода; отдельно проверяет видимость `all` в поиске на обоих размерах и `none` в parent epic на обоих размерах.
       - Уточнение про узкие строки Settings на 80×24: при 80 колонках панель настроек имеет известную вырожденную геометрию (`innerW` меньше ширины длинных подписей вроде `epic default priority:`), задокументированную в закрытом `BUG-01MAYNGZ4Y1Q9VW1M3B113Q3WN` — текстовая часть поля физически шириной 0 для всех типов полей. На 80×24 для этих строк проверено непустое выбранное значение модели/контрола (`GetCurrentOption()`), а на строках с положительной шириной поля — и видимый текст на экране. Ширина полей и позиция индикатора нашим фиксом не менялись.
    2. Существующие тесты выбора/поведения (`Enter`/клик, позиция индикатора, ширина, фильтры поиска, настройки) проходят: весь пакет `go test ./internal/tui -count=1` зелёный (включая `TestDropDownIndicatorsOnAllScreens` и тесты индикатора/фокуса).
    3. **UX baselines**: сервер пересобран (`GOBIN=/home/alexript/go/bin go install .`, тот самый бинарник MCP-процесса) и перезапущен, `tasking_server_info` подтвердил `server_stale=false` (`853deee`). Объективно по снимкам найдены 8 затронутых baselines (содержащие `before`-снимки `search`/`settings` или `entity-form` с пустым `entity-form.parent` у epic): `change-theme`, `create-first-task`, `delete-confirm-cancel`, `find-and-edit-task`, `search-entity-filters`, `search-fuzzy-unicode`, `search-group-sort`, `settings-display`. Остальные baselines не тронуты.
       - Для каждого выполнен `tasking_ux_replay` старого baseline на свежем сервере — все 8 дали 0 расхождений критериев (`same=true` для всех) и совпадающий `goal` с исходным. Затем все 8 перезаписаны через `tasking_ux_save_baseline` из этих свежих finished-replay прогонов (без `allow_stale_server`, все ответы `server_stale=false`; авто-коммиты сервера `719ec1b`…`05938e0`).
       - Контрольная проверка после перезаписи для каждого из 8: новый `tasking_ux_replay` против нового baseline + `tasking_ux_compare` → везде `diffs=0` (все критерии `same=true`), `new=0`, `reg=0`, `goal_changed=false`. 6 сценариев дают `goal=true`; `delete-confirm-cancel` и `find-and-edit-task` сохраняют исходный `goal=false` с идентичными прежним baseline критериями (без новых расхождений).
    4. **tape/GIF**: проверены все `docs/images/*.tape`. `settings.tape` открывает Settings — на новом `settings.gif` видно `Save scope: user ▼` (и заполненные остальные дропдауны). Формы создания сущностей открывают `demo.tape` и `entity-lifecycle.tape` — перезаписаны и они (в них дропдауны `Kind`/`Parent` теперь гарантированно заполнены). Остальные 4 tape ни Search, ни Settings, ни незаполненные дропдауны не показывают — не перезаписывались. Перезапись шла последовательно одним фоновым проходом vhs без сбоев, `unset NO_COLOR` уже есть в этих tape, бинарник свежий (`~/bin/tasking` из `853deee`). Объективная проверка цвета по HSV (`colored_share`, порог ≥0.7): `settings` 0.854, `demo` 0.881, `entity-lifecycle` 0.905; размеры и длительности сопоставимы (485–508 КБ для settings/entity-lifecycle, ~300 КБ demo). Кадры проверены визуально через PIL → PNG. Ссылки в README/docs не менялись, `git status` чист.
    5. **Стандартные проверки**: `gofmt`, `go test ./...`, `go test -race ./...`, `go vet ./...`, `go build .` — все прошли (бинарник `./tasking` после проверки удалён).
created_at: 2026-12-29T12:06:40.816058195Z
updated_at: 2026-12-30T15:16:40.731399218Z
completed_at: 2026-12-30T15:16:40.731399218Z
reopened_at: null
deleted_at: null
---

## Наблюдаемое поведение (агент, 2026-12-29, при replay baselines поиска)

На свежем экране поиска (/, 120×40) дропдауны «Kind», «State», «Has children» отображают ПУСТОЕ значение: область поля есть (фон поля, индикатор ▼ справа), но текста текущей опции нет, хотя фильтр фактически «all». Скрытый скриншот baseline (до и после изменения рендеринга форм) одинаков.

## Причина (проверено по коду, 2026-12-29)

tview.DropDown с currentOption=-1 (начальное состояние NewDropDown, dropdown.go:113) рисует вместо выбранной опции текст `d.noSelection` (dropdown.go, ветка «The drop-down is closed. Just draw the selected option»). Обёртка app.formItem (internal/tui/dropdown.go:22-28) вызывает `SetTextOptions("  ", "", "", "", "")` — пятый аргумент noSelection = пустая строка. Дропдауны поиска (search.go:95-97) не получают явный SetCurrentOption, в отличие от group/sort (search.go:118-119), поэтому до первого выбора опции поле пусто: пользователь не видит, что фильтр = «all». Дропдауны настроек и форм сущностей при старте могут иметь то же поведение (проверить все: Scope/Locale/Theme/NerdFont/Work selection/Git template, entity kind/parent, criteria/fixture state).

## Требуемое поведение

- Дропдаун с «выбрано по умолчанию всё/none» показывает текст этой опции с первого рендера: либо явный SetCurrentOption при инициализации (по образу group/sort), либо осмысленный noSelection-текст (локализованный, семантический цвет). Решение зафиксировать в result; текст появляется также в UX-снимках — сверить success criteria сценариев с поиском/настройками и повысить их версии при изменении.
- Не ломать поведение выбора (Enter/клик), позицию индикатора (см. открытый BUG-01MAYNGZ4Y1Q9VW1M3B113Q3WN) и ширину поля.

## Проверки

- tcell.SimulationScreen 120×40 и 80×24: все дропдауны поиска/настроек/форм показывают непустое значение на первом рендере.
- Стандартные: gofmt, go test ./..., go test -race ./..., go vet ./..., go build .
- Наблюдаемый вид меняется: обновить затронутые success criteria/baselines и tape/GIF по правилам AGENTS.md.

## Влияние

Низкое-среднее: пользователь не видит текущее значение фильтра/выбора до первого взаимодействия; в UX-снимках значения выглядят потерянными.
