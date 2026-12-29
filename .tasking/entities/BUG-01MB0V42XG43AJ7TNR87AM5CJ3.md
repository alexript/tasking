---
schema: 1
id: BUG-01MB0V42XG43AJ7TNR87AM5CJ3
kind: bug
title: Дропдауны без явного SetCurrentOption показывают пустое значение до первого выбора
priority: 40
parent: TSK-01MACYZ4H5GPB0MXWVZ45E57T5
created_at: 2026-12-29T12:06:40.816058195Z
updated_at: 2026-12-29T12:06:40.816058195Z
completed_at: null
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
