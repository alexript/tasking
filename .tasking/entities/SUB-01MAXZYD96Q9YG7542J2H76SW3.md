---
schema: 1
id: SUB-01MAXZYD96Q9YG7542J2H76SW3
kind: subtask
title: Документация и UX прокрутки форм
priority: 40
parent: TSK-01MAPR05HCX0CKBRJKKQJGDSSQ
depends_on:
    - SUB-01MAXZYD96Q9YG7542J0Z6Q8T7
result: |-
    Выполнено (docs в коммите с описанием multi-line text field scrolling и `scrollbars`; результаты UX-проверок и связанные баги ниже).

    ## Docs
    - `docs/keyboard-controls.md`: в общий абзац управления формами добавлено описание многострочных текстовых полей (перенос по словам по ширине поля; при открытии существующей записи курсор и прокрутка стоят в НАЧАЛЕ текста, а не в конце; Up/Down по строкам, PgUp/PgDn по страницам; индикатор `┃` при переполнении высоты под настройкой `scrollbars`, короткий текст без индикатора).
    - `docs/configuration.md`: у описания экрана настроек задокументирован ключ `scrollbars` (default `true`, управляет индикаторами вертикальной прокрутки переполненных панелей и многострочных полей; прокрутка работает и при `false`).
    - Новых строк локализации нет — `localetl` не требовался.

    ## tape/GIF
    Все 7 `docs/images/*.tape` и их GIF уже перезаписаны на этом же актуальном коде в предыдущей задаче `TSK-01MAXYQKF9SZD19RGG8MFC4V7S` (коммит `9e0fd66`, 30.12), после `3121989`, `cd39053` и `5fe779d`. Проверены объективно по цвету (HSV `colored_share` 0.854–0.951) и визуально по кадрам — формы с актуальным зонированием фона, отметками фокуса и областями TextArea уже на свежих GIF. Повторная перезапись без изменений TUI не нужна.

    ## Проверка UX-сценариев с формами и baselines
    1. Перед прогонами сервер был stale (`94df477` vs HEAD) — пересобран `go install` в `GOBIN=/home/alexript/go/bin` (бинарник MCP-процесса, а не `~/bin`) и перезапущен через SIGTERM; `tasking_server_info` подтвердил `server_stale=false` (`server_commit=11c9e0a`).
    2. Аудит дат всех 21 baselines относительно завершения кодовой части (`cd39053`, 28.12):
       - Формовые baselines `change-theme`, `settings-display`, `create-first-task`, `find-and-edit-task`, `move-entity`, `search-group-sort`, `grouping-newcomer`, `search-fuzzy-unicode` уже были перезаписаны 29.12 после правок форм (в т.ч. после `cd39053`), т.е. уже содержат `scrollableTextArea`.
       - `dependencies-edit` / `dependencies-validation` перезаписаны 29.12 10:46Z (после `cd39053`), TextArea там нет.
       - Единственный baseline с TextArea формы регрессионного плана старше `cd39053` — `regression-plan-newcomer` (26.12). Он НЕ обновлялся здесь, потому что его перезапись закреплена за открытыми подзадачами `SUB-01MB1GXZG5HKEM5N0ZSSTWH42F` (починка маршрута replay — лишние пустые кейсы, disabled case, разметка Login blocked) и `SUB-01MB1GXZG5HKEM5N0ZSVRAJES3` (обновление baseline и смежных сценариев) под `TSK-01MAY10R78ZFBDFHZZJAK0TZSN`. Baselines `search-entity-filters` и `trash-restore` закреплены за открытой задачей `TSK-01MB0V3HX253NQXB0NM7VRA72F`. Их здесь не трогали во избежание дублирования и конфликтов.
    3. Прогоны `tasking_ux_replay` для `create-first-task`, `find-and-edit-task`, `settings-display` на свежем сервере выявили дефекты самой инфраструктуры UX/replay, а не прокрутки TextArea. Чтобы не перезаписывать корректные baselines грязными прогонами (в чужой теме и с кликом в (0,0)), существующие baselines сохранены без перезаписи. Все найденные затруднения сразу заведены в Tasking и связаны с этой подзадачей через related:
       - **BUG-01MB3KKRJKDKQ9M51Z4PCSMS0V** (prio 60, под `TSK-01MB0V3HX253NQXB0NM7VRA72F`): коммит `49e4ec5` изменил `rebindRecordedAction` — для кликов с `control_id` БЕЗ координат (`X=0,Y=0`) он вычисляет `target.Bounds + (0 - previous.Bounds)`, стирает `ControlID` и кликает в `(0,0)` (`entity-form.save` превращается в `{"click": {}}`). Подтверждено на шаге 6 `create-first-task` (`RPT-01MB3KDXE2HJHZRVT9WHDRCD18` и последовательный повтор — детерминированно, не гонка): `before`-снимки baseline и replay идентичны (`priority=20abc`), но шаг 6 уходит в (0,0) и 10/13 критериев каскадно дивергируют.
       - **BUG-01MB3KN88G31NB6SRGW8FRW35K** (prio 60, под той же задачей): `loadUXFixtureConfig` берёт базой живой `s.Config` MCP-сервера, а `pinConfigLocale` фиксирует только `locale`. В `~/.config/tasking/config.yaml` сейчас `theme: light`, `nerdfont: always`, `default_priority.bug: 10` — после перезапуска сервера UX-сессии идут в теме `light` (`#800080` Accent / `#000000` text / `#696969` muted), тогда как baselines записаны под `catppuccin-macchiato`. Влияет и на `settings-display` (критерий `nerdfont_never` расходится).
       - Известный ранее `BUG-01MB0C599W5YERD9AZQXWB85X9` (фантомные группы `Research renamed` из `~/.local/state/tasking/groups` в каждой UX-сессии) также наблюдался во всех прогонах — дубликат не создан.

    ## Живая UX-проверка прокрутки (не replay)
    Прогнана интерактивная UX-сессия `UXS-01MB3KPRKZNJQ4NQXBJAVVVC96` (`create-first-task`, persona newcomer, en-US, 120×40, на нестейлом сервере, отчёт `RPT-01MB3KPRKZNJQ4NQXBJAVVVC96`, завершена `tasking_ux_finish`; `goal_achieved=false` честно указан, т.к. цель была целевой проверкой поля, а не всей 5-сущностной иерархии; в baseline не сохранялась):
    - Форма создания: пустое `Description` открывается с начала и без ползунка; после ввода 40 строк появляется ползунок прокрутки.
    - После Save и повторного открытия сущности по `Enter` форма редактирования открывается С НАЧАЛА текста (`L01` видна на первой строке поля, `L40` отсутствует, ползунок вверху) — требуемое поведение фикса `3121989`/`cd39053` работает в реальном TUI.
    - В ходе этой проверки найден и сразу заведён дефект самой обёртки: **BUG-01MB3KRBP2K3B4BQ3S2K44K11C** (под родителем `TSK-01MAPR05HCX0CKBRJKKQJGDSSQ`, связан с подзадачей) — ползунок `┃` рисуется внутри текста на колонке ~102 вместо правого края области ввода (~116), т.к. `textViewport()` в `internal/tui/textarea.go` уменьшает `width` на `labelWidth`, но не сдвигает `x` на `labelWidth`. Из-за активного дочернего бага родительскую задачу завершать сейчас нельзя — следующий `pick_work` подхватит баг.

    ## Стандартные проверки
    Пройдены полностью: `go test ./...`, `go test -race ./...`, `go vet ./...`, сборка (`go build -o /tmp/tasking-check .`, временный бинарник удалён), `git diff --check` чист. Go-код в этой подзадаче не менялся (только docs), поэтому покрытие не деградировало.
created_at: 2026-12-28T09:33:14.406518912Z
updated_at: 2026-12-30T14:00:53.466984038Z
completed_at: 2026-12-30T14:00:53.466984038Z
reopened_at: null
deleted_at: null
---

Обновить соответствующие docs и затронутые tape/GIF; проверить UX-сценарии с формами и обновить только затронутые baselines из fresh finished runs. Стандартные проверки и localetl validate при новых строках.

<!-- tasking-decompose:fingerprint=07e6dfdf93e2faf6c379d8ffe0e241287910c762d91f419ce78bb3e18feb7df9:index=2 -->
