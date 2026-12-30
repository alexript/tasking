---
schema: 1
id: SUB-01MAXY63Z5YWZW53G2BC240VFT
kind: subtask
title: Локализация, документация и UX контекстных подсказок
priority: 60
parent: TSK-01MAXWCY8CS87B6ZSFNQY50EDR
depends_on:
    - SUB-01MAXY63Z5YWZW53G2BA6RE088
result: |-
    Выполнены локализация, документация и проверка/актуализация UX baselines для контекстных подсказок. Коммит локалей и документации: `6c58b96` (`chore(l10n): prune stale footer hint keys and document contextual hint strip`). Изменения baselines зафиксированы серверными авто-коммитами `ux.save_baseline`. Рабочее дерево чистое, `server_stale=false` (после коммита бинарники `/home/alexript/go/bin/tasking` и `/home/alexript/bin/tasking` пересобраны, MCP перезапущен).

    1. Локализация (`localetl`, все 9 локалей):
    - Аудит показал, что ключи самих привязок `ca6bac0` переведены во все локали, но после удаления дублирующих локальных нижних полос подсказок в `ca6bac0` остались 23 мёртвых ключа `*_footer` и `*_hint` (ни один не встречается даже как подстрока во всех `.go` файлах, включая тесты и конкатенации). Все 23 удалены штатно через `localetl delete` во всех локалях (`tui.agent_footer`, `tui.dependencies_footer`, `tui.diagnostics_footer`, `tui.logic_*_footer` (7 шт.), `tui.ready_footer`, `tui.restore_footer`, `tui.ux_*_footer` (5 шт.), `tui.persona_smoke_hint`, `tui.regression_history_hint`, `tui.regression_run_summary_hint`, `tui.resource_*_hint` (4 шт.)).
    - Оставшаяся справочная строка `tui.fixture_hint` (`harness: key, text, click, resize`) была не переведена в 6 локалях (сырой английский текст) — переведена через `localetl update` в `ru-RU`, `de-DE`, `es-ES`, `fr-FR`, `it-IT`, `ja-JP`, `ko-KR`, `zh-TW` (имена полей действий сохранены, как в `tui.criteria_hint`). `tui.criteria_hint` и `tui.regression_case_form_hint` уже были переведены во всех 9 локалях.
    - Финальный `localetl validate` → `OK: 9 locales, 866 keys each`.

    2. UX baselines из свежих finished прогонов (на `server_stale=false`, без `allow_stale_server`):
    - Скан всех 21 baseline показал: 13 уже записаны свежими прогонами после коммита контекстных подсказок `ca6bac0` (2026-12-30 14:36). Из записанных до `ca6bac0` обновлены 8 ниже (не реплеем: каждый сохранён из новой интерактивной сессии `tasking_ux_start` → `tasking_ux_action` → `tasking_ux_finish`; у всех `replay_of_report_id` отсутствует/null и вычисленный `goal_achieved=true` со всеми критериями `achieved=true`; для каждого выполнены `tasking_ux_save_baseline`, последующий `tasking_ux_replay` по имени с `goal=true`/`source_goal=true`/всеми `same` и `tasking_ux_compare` с `regressed=[]`, `new=[]`, `incompatibilities=[]`):
      - `dependencies-edit`: `RPT-01MB4AF1ZZGKSZYTWPNVRYDCD8` (11/11 критериев, replay `RPT-01MB4AF4N6FZQ724SJWCQ4TYMD`).
      - `dependency-readiness`: `RPT-01MB4AGK90AW8MR3AXFE4PKYDC` (10/10, replay `RPT-01MB4AGMZSB32QJPV26JMKDSGR`).
      - `documents-markdown-view`: `RPT-01MB4AFAF48XFP604W53WB6RCY` (14/14, replay `RPT-01MB4AFD9W9RRK10WNS7THTGMA`).
      - `grouping-newcomer`: `RPT-01MB4AFFTCN4XHYWKHRK6E3WXE` (7/7, replay `RPT-01MB4AFGWTD3Q2X4PM6D3MC58Y`).
      - `ready-work-ranking`: `RPT-01MB4AFJ16XV21PKXDRR1ZFK9C` (10/10, replay `RPT-01MB4AFJTNPGB3AEER985J3F4H`).
      - `tree-layout-scrolling`: `RPT-01MB4AFKTP19Q5CD57JK0GHPYT` (11/11, replay `RPT-01MB4AFMWHHRF822KPTCKQFZNM`).
      - `tree-navigation`: `RPT-01MB4AFPMZPWH30HQ3386MD719` (12/12, replay `RPT-01MB4AFR960M9Q11AD3SE8RFVF`).
      - `complete-reopen-hierarchy`: `RPT-01MB4AFS62NMPDWCNJX4EZ61AM` (43 шага — в пределах сценарного `max_steps: 120` при replay, 13/13 критериев, replay `RPT-01MB4AFVK851Q5BBYE2G2J47ZM`). Его прежний baseline имел сломанный replay (`unknown UX control "entity-form.result"` на шаге 11: старые координатные клики по дереву выбрали task вместо subtask из-за строк пользовательских групп, см. открытый `BUG-01MB0C599W5YERD9AZQXWB85X9`). Новый baseline снят свежим интерактивным маршрутом строго по цели YAML с адаптивной навигацией по дереву (проверка Details после каждого шага), реальными ошибками пустого result (`Error: ... result must contain non-whitespace text`), заполнением Result в `entity-form.result`, завершением `x` и переоткрытием `x` (в `main.details` проверено `Reopened at:` и `done`).
    - Для 7 реплеящихся baselines использован перенос проверенных replay-действий в новую интерактивную сессию; чистые `control_id`-клики без координат (кнопки Save) передавались с `control_id`, координатные клики — по точным перепривязанным `(x,y)` без `control_id`, чтобы не схлопываться в центр списка. Наше недавнее исправление `ux_finish` (`2413a93`) подтвердило работу на практике: одна первая попытка `dependency-readiness` честно записала вычисленный `goal=false` и вернула `warning` вместо флага `true`, baseline при этом не перезаписывался, после исправления кликов получен честный `goal=true`.
    - Сознательно не перезаписаны чужие открытые области: `regression-plan-newcomer` (отдельная открытая подзадача `SUB-01MB1GXZG5HKEM5N0ZSVRAJES3`; её replay/compare на текущем коде проверены — `goal=true`, `regressed/new` пусты) и `ready-work-empty-refresh` (её replay падает на 2 критериях из-за отдельного открытого бага `BUG-01MB3NHY4K4D4VC84Z2WN9ESVR` про ULID-пути в `storage_write`, а не подсказок — перезапись маскировала бы этот баг). Итоговый `tasking_validate` → `valid: true`.

    3. GIF / tape:
    - Все 7 `*.tape` и `*.gif` уже записаны ПОСЛЕ `ca6bac0` (14:36) и после цветового контраста `5979c20` (15:17): `demo`/`entity-lifecycle`/`settings` — коммит `e383077` (18:16), `navigation`/`ux-resources` — `9e0fd66` (16:42), `regression-plans` — `804b7be` (20:20, после скоупа регрессионных клавиш `a32e672` в 20:14), `logic` — `28e49e6` (23:09, с пересобранным бинарником, включающим `eef6b97` и `a105f11`). Все `.tape` последний раз менялись в `9e0fd66` или раньше своего `.gif` (кроме `logic.tape`, обновлённого вместе со своим `.gif`).
    - Единственные изменения привязок после тех записей — `a32e672` (подсказки кейсов регрессий, уже вошли в `regression-plans.gif` и `logic.gif`) и `a105f11` (подсказки `a add`/`r remove` на странице `dependencies`), а ни один tape не открывает страницу `dependencies` или `regression-plan-form` (проверено по содержимому tape). Перезапись была бы пустым повторением на слабом хосте (2 CPU, 3.8 ГБ RAM).
    - Объективная проверка записей выполнена: PIL-сканирование кадров всех 7 GIF (все многосекундные, 544–1575 кадров; цветные кадры catppuccin-macchiato с цветовыми пикселями есть во всех, нулевой минимум только на стартовом shell-промпте) и визуальный просмотр через `ReadMediaFile` кадров из середин `demo.gif` (ready: `Tab/Backtab switch focus · Enter open · Esc close`), `entity-lifecycle.gif` (форма: `Tab/Backtab switch focus · Enter activate · Esc cancel`) и `settings.gif` (`Tab/Backtab switch focus · Enter activate · Esc close`) — все показывают актуальные контекстные подсказки в цветной теме, а не старую навигацию главного экрана.

    4. Документация и заведённый баг:
    - `docs/keyboard-controls.md` дополнен описанием единого механизма полоски подсказок (`HintsFor(frontPage)`, глобальные действия только на `main`, `ScreenBinding.Pages`/`Available` через `HasFocus()`, клавиши форм и transient-модалок, зависимость от фокуса, удаление дублирующих нижних панелей и что оставшиеся малые строки — справочные поля, а не клавиши; правила `q`/`Ctrl-C` и содержимого Help), уточнено где работает `?` (main и регрессии; закрытие Esc/`?` с возвратом на исходную страницу).
    - При аудите обнаружен и немедленно заведён баг `BUG-01MB4AE02NABCQEPMN3FZWW0T7` (parent `TSK-01MAXWCY8CS87B6ZSFNQY50EDR`, prio 50): `fitHints` дописывает `tui.more_keys` (`… ? all keys`) при переполнении полоски даже на страницах без обработки `?` (по `navigation.go:148-161` глобальные действия вызываются только на `main`), поэтому узкая полоска форм обещает мёртвую клавишу. Баг не закрывал в рамках docs-задачи, чтобы не менять отрисовку и кадры без отдельного решения.

    5. Стандартные проверки: полная цепочка `go test ./...`, `go vet ./...`, `go build`, `go test -race ./...`, покрытие `scripts/check-coverage.sh` завершилась с `HINTS_EXIT=0` (общее покрытие 86.1%). Временные файлы удалены, дерево чистое, `tasking_validate` → `valid: true`, `server_stale=false`.
created_at: 2026-12-28T09:02:29.861092858Z
updated_at: 2026-12-30T20:46:17.233924872Z
completed_at: 2026-12-30T20:46:17.233924872Z
reopened_at: null
deleted_at: null
---

Добавить новые строки через localetl для 9 локалей, обновить docs/keyboard-controls.md и затронутые tape/GIF, перезаписать затронутые UX-сценарии/baselines из fresh finished runs, проверить стандартные test/race/vet/build/coverage.

<!-- tasking-decompose:fingerprint=404b54dc97cb8d8a49af9a79b44ac7fb45a28296ac235f1779402132ecffb670:index=4 -->
