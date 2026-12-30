---
schema: 1
id: BUG-01MB3KN88G31NB6SRGW8FRW35K
kind: bug
title: UX-сессии наследуют theme/nerdfont/default_priority из конфига сервера (s.Config) вместо изолированного дефолта
priority: 60
parent: TSK-01MB0V3HX253NQXB0NM7VRA72F
related_to:
    - SUB-01MAXZYD96Q9YG7542J2H76SW3
result: |-
    Исправлено в коммите 1cbfd04 (план обновлён в серверном коммите dc90bf0, обновления baselines — серверные коммиты ux.save_baseline, HEAD на момент закрытия 018aa8b).

    Что сделано:
    1. Из UXAppOptions удалено поле Config: теперь ни MCP-сервер (internal/mcpserver/server.go), ни replay внутри TUI (internal/tui/ux_replay.go), ни smoke-прогоны из форм персоны и сценария (persona_form.go, scenario_smoke.go) физически не могут передать живой конфиг хоста/сервера в UX-сессию. В replay и smoke-фабриках также явно прокидывается Locale из SessionOptions (locale репорта/сценария).
    2. loadUXFixtureConfig (internal/tui/ux_app.go) всегда строит базу sourceConfig из свежего config.Default() с закреплёнными nerdfont="never" и locale (options.Locale, при пустом — l10n.DefaultLocale en-US). Выбран явный nerdfont="never" вместо "auto" из Default(), потому что "auto" зависит от переменной окружения NERDFONT процесса сервера и наличия иконочного шрифта в терминале; "never" гарантирует одинаковые текстовые маркеры (E/S/T/U/B) и прямоугольные рамки на любой машине. pinUXBaseConfig заменил pinConfigLocale. Поверх базы, как и прежде, применяются fixture.Configuration.User и fixture.Configuration.Project, а также явные действия настроек внутри сессии; закреплённая база используется и в замыкании loadConfig для перезагрузок (Apply session, Reset, Save). Проверено, что существующим сценариям правки fixture не нужны: change-theme выбирает и проверяет темы явными шагами и не фиксирует имя унаследованной темы при Reset; settings-display сам переключает nerdfont auto/never/always; create-first-task ожидает дефолтный priority 20 (теперь не зависит от host default_priority.bug: 10).
    3. Тесты:
       - internal/tui/ux_config_isolation_test.go: при враждебном XDG user config (theme: light, nerdfont: always, default_priority.bug: 10, scrollbars: false, search.limit: 7, locale: ru-RU) и env NERDFONT=1, LANG=ru_RU.UTF-8 сессия стартует и после ApplySession сохраняет дефолтную тему (ColorTheme.Name=default), nerdfont=never, символы букв, priority=20, search.limit=100 и закреплённую locale (en-US/ru-RU/дефолтную при пустом Locale); отдельно проверено, что слои fixture.Configuration переопределяют базу (theme: dark, nerdfont: always, bug: 42), а непереопределённые ключи не протекают из host.
       - internal/mcpserver/ux_config_isolation_test.go (реальный in-memory MCP протокол): сервер с NewWithConfig (theme: light, nerdfont: always, default_priority.bug: 10, locale: ru-RU) и NERDFONT=1 стартует plain-сессию с Tasking Default / never и нулём PUA-глифов, а layered-сессию с fixture.configuration.user — с Dark / always и иконками.
       - Обновлены тесты в ux_app_test.go (Config больше не принимается, локаль закрепляется независимо от LANG).
    4. Документация: docs/mcp-server.md, docs/configuration.md, AGENTS.md и продуктовый план DOC-01MAC8TJ9VF5KXW9BJE899823Z описывают детерминированную базу UX-конфига.

    Проверки: gofmt, go vet ./..., go test ./..., go test -race ./... (rc=0), go build . и coverage (86.2%, минимум 60%) прошли; tasking_validate valid=true. Бинарники пересобраны (go install и /home/alexript/bin/tasking), MCP перезапущен, server_stale=false.

    Baselines: на новом сервере все 20 проверявшихся ранее рабочих baselines прошли ux_replay с goal=true, всеми критериями same и пустыми reg/new в ux_compare, и начали стартовать с 0 PUA-глифов независимо от ~/.config/tasking/config.yaml (в котором стоит nerdfont: always и др.). Для синхронизации сохранённых снимков с новой канонической темой/маркерами все эти 20 затронутых baselines перезаписаны через tasking_ux_save_baseline строго из свежих интерактивных сессий (не replay-отчётов, goal=true и все критерии achieved, replay_of_report_id пуст): change-theme (RPT-01MB4E3MZX4HJP9HCK26EMPJQP), complete-reopen-hierarchy (RPT-01MB4E3VGCPNMHZW4XA4YT276F), create-first-task (RPT-01MB4E409MXPVVM6D3EV2BZ12Q), delete-confirm-cancel (RPT-01MB4E44RZGJ65M25G4FNBEE0Z), dependencies-edit (RPT-01MB4E46D5R9MGMNS794B9JA4M), dependencies-validation (RPT-01MB4E4C1DJKD2MXMR8XB53902), dependency-readiness (RPT-01MB4E4P22YEEN4D0AACXP8KV8), documents-markdown-view (RPT-01MB4E4SDZTFE8C71TRK7FQD6G), find-and-edit-task (RPT-01MB4E4YHZGH0HG2TEA49R3CFX), grouping-newcomer (RPT-01MB4E53FJXK2600NY8FYH0KTW), move-entity (RPT-01MB4E55H0S7FZ1HQG9TSPBW8Y), ready-work-ranking (RPT-01MB4E58TV5YXDWNTE8PVG4121), regression-plan-newcomer (RPT-01MB4E59WYTY1JMSXQZGEBGX8C), search-entity-filters (RPT-01MB4E5FXACRBW8S64TJSGW3SS), search-fuzzy-unicode (RPT-01MB4E5NS3J54RVZPW8VY2WH56), search-group-sort (RPT-01MB4E5RKFM4TYBKQ8BP35Y3G9), settings-display (RPT-01MB4E5YYDN7TVE9MEEYW24DTA), trash-restore (RPT-01MB4E64TBG9Q9BR7Q56V69X0Q), tree-layout-scrolling (RPT-01MB4E65ZE47MXYE0R8MZXBYMZ), tree-navigation (RPT-01MB4E6846DTJFT81VXK7YTJYG). Каждый новый baseline повторно проверен ux_replay + ux_compare (ok=True для всех 20). Оставшийся baseline ready-work-empty-refresh по-прежнему падает в replay ровно на двух критериях (enter_opens_unblocked_work, work_appears_after_unblock) из-за отдельного открытого бага BUG-01MB3NHY4K4D4VC84Z2WN9ESVR (storage_write при replay), который этим багом не маскируется и не закрывается.
created_at: 2026-12-30T13:53:58.032653412Z
updated_at: 2026-12-30T21:38:00.93118419Z
completed_at: 2026-12-30T21:38:00.93118419Z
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
