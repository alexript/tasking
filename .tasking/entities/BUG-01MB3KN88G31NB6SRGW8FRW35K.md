---
schema: 1
id: BUG-01MB3KN88G31NB6SRGW8FRW35K
kind: bug
title: UX-сессии наследуют theme/nerdfont/default_priority из конфига сервера (s.Config) вместо изолированного дефолта
priority: 60
parent: TSK-01MB0V3HX253NQXB0NM7VRA72F
related_to:
    - SUB-01MAXZYD96Q9YG7542J2H76SW3
created_at: 2026-12-30T13:53:58.032653412Z
updated_at: 2026-12-30T13:56:20.611374276Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Наблюдаемое поведение (2026-12-30, при проверке UX baselines форм для SUB-01MAXZYD96Q9YG7542J2H76SW3)

После перезапуска MCP-сервера на актуальный бинарник (HEAD 11c9e0a, server_stale=false) свежие UX-сессии и replay существующих baselines идут в теме `light` с Nerd Font иконками, хотя сами baselines записаны в `catppuccin-macchiato` (и снимки контролов без иконок, либо с другим набором иконок).

Пример на baseline `find-and-edit-task` (`source_report_id=RPT-01MB12QKJ8G596ZWWBBC1W2PD9`, записан 2026-12-29T14:19:42Z):
- В `baseline_actual` снимков цвета `catppuccin-macchiato` (`#91d7e3`, `#cad3f5`, `#a5adcb`).
- В replay `RPT-01MB3K47BJMQDN32GTC7HW2WXB` (`server_stale=false`) цвета в снимках: `#800080` (Accent), `#000000` (PrimaryTextColor), `#696969` (SecondaryTextColor/Muted) — это точная палитра встроенной темы `light` (`internal/theme/theme.go:113-127`: Accent=tcell.ColorPurple `#800080`, PrimaryText=Black, Secondary/Muted=DimGray).

Текущий `~/.config/tasking/config.yaml` на машине содержит: `theme: light`, `nerdfont: always`, `default_priority.bug: 10`, `locale: ru-RU` (mtime 2026-12-29 17:11:11 +0300 = 14:11:11Z, т.е. ДО записи baseline в 14:19Z — прежний MCP-сервер держал в памяти старый `s.Config` с `theme: catppuccin-macchiato` до перезапуска, а новый сервер загрузил `theme: light`). Проектный `.tasking/config.yaml` в репозитории задаёт только `schema_version: 1`.

## Причина (проверено по коду)

1. `internal/mcpserver/server.go:66` передаёт в `tui.UXAppOptions` `Config: s.Config` — эффективный конфиг MCP-сервера, загруженный через `config.Load` с реальными слоями XDG system/user config пользователя.
2. `internal/tui/ux_app.go:100-108` (`loadUXFixtureConfig`): `sourceConfig := options.Config` (при nil — `config.Default()`), и `pinConfigLocale` переопределяет ТОЛЬКО `locale`. Остальные значения пользовательского XDG-конфига из `s.Config` — `theme`, `nerdfont`, `default_priority.*`, `scrollbars`, `search.*`, `keys` — наследуются UX-сессией как базовые, если `fixture.Configuration` их явно не переопределяет.
3. Поэтому вид UX-сессии зависит от содержимого `~/.config/tasking/config.yaml` и от момента старта MCP-процесса. Это тот же класс утечки, что уже закрыли для `locale` (`pinConfigLocale` по AGENTS.md), но для остальных настроек темы/иконок/приоритетов он остался открытым.

## Влияние

- Replay и compare baselines дают ложные расхождения в цветах снимков, текстах кнопок/полей с иконками (`󰍉 Fuzzy: ` вместо `Fuzzy: `, `nerdfont_never` и т.п.) и дефолтных приоритетах — даже на неизменившемся коде TUI, просто потому что перезапущен MCP-сервер или у другого разработчика другой `~/.config/tasking/config.yaml`.
- Baselines перестают быть переносимыми между машинами и сессиями.

## Что сделать (направление, решить при выполнении)

- В `loadUXFixtureConfig` (или на стороне передачи `UXAppOptions.Config` для UX-сессий) брать детерминированную базу `config.Default()` (с закреплённой `locale` сессии и явным дефолтом `nerdfont`, например `never` или значение из Default — зафиксировать выбор и совместимость с существующими сценариями), а НЕ живой `s.Config` сервера с пользовательскими переопределениями. Слои `fixture.Configuration.User` и `fixture.Configuration.Project` должны накладываться поверх этой базы как сейчас.
- Проверить, что сценарии, которым нужна конкретная тема (например `change-theme`), задают её через `fixture.configuration` или явные действия, а не полагаются на тему машины автора записи.
- Согласовать с `BUG-01MB0C599W5YERD9AZQXWB85X9` (протечка пользовательских групп из XDG state в UX-дерево): обе причины ломают переносимость UX-снимков между машинами.

## Проверки

- Регрессионный тест: внешний конфиг с `theme: light`, `nerdfont: always`, `default_priority.bug: 10` → UX-сессия без `fixture.Configuration` стартует с дефолтной темой, ожидаемым `nerdfont` и дефолтными приоритетами из `config.Default()`, независимо от `options.Config` сервера; при заданном `fixture.Configuration` побеждают значения фикстуры.
- После исправления + перезапуска нестейлого MCP: сценарии форм стартуют в одной и той же теме/наборе иконок независимо от `~/.config/tasking/config.yaml`.
