---
schema: 1
id: BUG-01MB0C599W5YERD9AZQXWB85X9
kind: bug
title: 'UX-сессии протекают: пользовательские epic-группы из XDG state попадают в изолированный проект'
priority: 200
parent: TSK-01MA25V5VEJF1H2D0DWD39M9BS
related_to:
    - BUG-01MB3KKRJKDKQ9M51Z4PCSMS0V
result: |-
    Исправлено в коде коммитом 67e781a (документация и план включены в него; обновления baselines — серверные коммиты ux.save_baseline, HEAD на момент закрытия 2930547). Бонусом через эту проверку были выявлены и ранее исправлены связанные причины машинно-зависимых UX-снимков (BUG-01MB3KN88G31NB6SRGW8FRW35K — тема/nerdfont/приоритеты из конфига сервера — коммит 1cbfd04; BUG-01MB3NHY4K4D4VC84Z2WN9ESVR — replay storage_write — коммит 8c01a70).

    Что сделано по этому багу:
    1. В `Service` (internal/service/service.go, internal/service/groups.go) добавлено поле `groupStore *state.GroupStore` и экспортируемый `SetGroupStore(store *state.GroupStore)` (`nil` возвращает дефолтный XDG-стор). Все 7 методов работы с группами (`UserGroups`, `CreateGroup`, `RenameGroup`, `DeleteGroup`, `RestoreGroup`, `UnassignEpic`, `assignEpic`) переведены с прямого `state.NewGroupStore()` на `s.groupStoreOrDefault()`. Поэтому один и тот же изолированный стор используется для групп, членств и файла блокировки `.lock`.
    2. В UX-конструкторе `createUXProject` (internal/tui/ux_app.go) для `researchService` устанавливается `state.NewGroupStoreAt(filepath.Join(temporaryRoot, ".ux-groups"))` — каталог внутри временного корня UX-сессии вне `.tasking`. Реальные XDG-переменные процесса не меняются. Группы, созданные внутри UX-сеанса (включая smoke-прогоны из TUI), пишутся в этот стор, переживают действие `restart` и удаляются вместе с временным корнем при закрытии. Глобальная шина событий групп в памяти TUI не подписана (TUI читает группы через `Service.UserGroups()`), поэтому межпроцессных эффектов нет; события содержат `ProjectHash` временного проекта.
    3. В `CloseUX` добавлена очистка файла session state временного проекта (`state.Path(root)`) и пустого каталога `state.ProjectDirectory(root)` (через `os.Remove` — непустые каталоги никогда не удаляются): ранее `restart` оставлял `.yaml` session state с хешем временного проекта в реальном XDG state. Других глобальных чтений/записей XDG state в `Service`/`UXDriver` вне session state (изолированного через зависимости) и `GroupStore` не обнаружено.
    4. Документация `docs/mcp-server.md`, `AGENTS.md` и продуктовый план `DOC-01MAC8TJ9VF5KXW9BJE899823Z` дополнены правилом изоляции стора групп. Существующие реальные файлы групп пользователя на диске руками не удалялись (оставлены нетронутыми, но UX-сессиям больше не видны).

    Тесты (новые):
    - `internal/service/groups_store_override_test.go` (`TestServiceGroupStoreOverrideIsolatesAndRestoresDefault`): при стороне default store в `UserGroups` пусто, группа создаётся только в `NewGroupStoreAt(isolatedDir)`, `SetGroupStore(nil)` возвращает видимость default store, изолированная группа в default store не протекает.
    - `internal/tui/ux_groups_isolation_test.go` (`TestUXSessionGroupStoreDoesNotLeakHostXDGGroups`): на изолированном `XDG_STATE_HOME` хоста созданы группы с точными именами из бага (`Research renamed renamed`, `Research`), но `StartUXDriver` на фикстуре без групп возвращает пустой `UserGroups`, в тексте дерева снимка нет `Research renamed renamed` / `Research ·`. Созданная в UX группа `UX local group` и назначенный ей эпик переживают `Perform` с `restart` (1 группа, 1 активная членство), дефолтный стор хоста после этого содержит ровно исходные 2 группы (UX-группа туда не записалась), а после `Close` временный корень и файл session state в XDG отсутствуют.

    Проверки и отсутствие записей в реальные группы:
    - До и после полных `go vet ./...`, `go test ./... -count=1`, `go test -race -p 1 -timeout 20m ./... -count=1` (rc=0, все пакеты зелёные, включая `mcpserver` и `tui`), coverage (86.2%, порог 60%) и массовых UX-прогонов проверялся sha256 всех 4 JSON-файлов в `~/.local/state/tasking/groups/groups/*.json` и `memberships/*.json` — во всех случаях `sha256sum -c: OK` (0 байтов записи в реальный group store).
    - Примечание по среде: параллельный `go test -race` с `-p 2` на этом хосте непригоден из-за постоянной фоновой нагрузки процесса `kimi-code` (~80–114% CPU), вызывавшего голодание пакетов и таймауты лимитов. Отдельно обнаруженную настоящую гонку чтения/записи `App.Session` под нагрузкой завёл в Tasking как `BUG-01MB4HZQJW3BDE1HMGJPF0D2DC` (под задачей `TSK-01MB0V3HX253NQXB0NM7VRA72F`, приоритет 80).

    UX baselines после пересборки бинарников и проверки `server_stale=false`:
    - Все 20 ранее содержавших строку `Research renamed renamed` baselines перезаписаны через `tasking_ux_save_baseline` из свежих интерактивных finished-прогонов (не replay-отчётов, `goal=true`, все критерии achieved, `replay_of` пуст — проверено отсутствием флага в отчётах и успешным сохранением без `allow_replay_report`). Основные новые source_report_id: change-theme `RPT-01MB4MNTT27XC4X6592J32MYNK`, complete-reopen-hierarchy `RPT-01MB4MPTF39MATSTCC969QHBXJ`, create-first-task `RPT-01MB4MQB0W4G89NN3CHZ16FYJR`, delete-confirm-cancel `RPT-01MB4MQVE3NNBB4X6D7431M0C1`, dependencies-edit `RPT-01MB4MR380MRH2STTS5RV7QVTC`, dependencies-validation `RPT-01MB4MRS987QN013N835K3NT1D`, dependency-readiness `RPT-01MB4MSC4VGSQFQ7DME4C2PWP5`, documents-markdown-view `RPT-01MB4MSQGPTRDXEG426ZWQ33TA`, find-and-edit-task `RPT-01MB4MTAZ3N6HE3AM602JB6JBS`, move-entity `RPT-01MB4MV2MVTG6NSCRH4Q9DQ2PW`, ready-work-empty-refresh `RPT-01MB4MVEJ42QY0NMWTM31RQA22`, ready-work-ranking `RPT-01MB4MVJC20DQERRZK81G5W9NS`, regression-plan-newcomer `RPT-01MB4MVQ0MKARNAQDTK7KG5PRH`, search-entity-filters `RPT-01MB4MWCNBGYW7Q6M2FH1VX3N0`, search-fuzzy-unicode `RPT-01MB4MX8N8559C7ETE3H3CFJCA`, search-group-sort `RPT-01MB4MXGJ003B0307G9FP1ENT0`, settings-display `RPT-01MB4MY7PYPDFPNYGJQZDMRXS7`, trash-restore `RPT-01MB4MZ4SB6TRJCQZCV71XD1GF`, tree-layout-scrolling `RPT-01MB4MZAVM7HMYBZ57YGS3JMBB`, tree-navigation `RPT-01MB4MZHJBCA6G2R09207CCGM1`.
    - `grouping-newcomer`: старый маршрут содержал координатные клики, привязанные к фантомным строкам групп, и создавал группу `Research` с ошибкой дубля (критерий `empty_group` проходил за счёт чужой фантомной группы). Записан чистый свежий интерактивный маршрут (`RPT-01MB4MN2Q0YCWVQ74FZQN9T7D8`, 19 шагов, все 7 критериев achieved, `replay_of` пуст): создание новой `Research` (`Research · 0`), назначение эпика через форму с ресайзом 80×24 при активной форме назначения (`Research · 1`), переименование в `Research renamed`, `restart` с сохранением группы.
    - Финальная сводная проверка всех 21/21 baselines через `tasking_ux_replay` + `tasking_ux_compare` на `server_stale=false`: 21/21 имеют `ok=True`, `goal_achieved=true`, `source_goal_achieved=true`, `bad=[]`, `reg=0`, `new=0`, а сохранённые снимки не содержат `Research renamed renamed` и начинаются с 0 PUA-глифов. `tasking_validate` — `valid=true`. Дерево git чистое.
created_at: 2026-12-29T07:45:11.484274161Z
updated_at: 2026-12-30T23:39:49.979838645Z
completed_at: 2026-12-30T23:39:49.979838645Z
reopened_at: null
deleted_at: null
---

## Что произошло (2026-12-29, UX-сессия documents-markdown-view RPT-01MB0BPKSFM190A7MGJJRE1348)

UX-сессия запускается на свежем изолированном корне /tmp/tasking-ux-33694361 с фикстурой без групп, но в дереве главного экрана отображаются фантомные секции групп: «Research renamed renamed · 0», «Research · 0», «Ungrouped · 1». Те же строки присутствуют в снапшотах существующих baselines (documents-markdown-view, complete-reopen-hierarchy, dependency-readiness, find-and-edit-task, grouping-newcomer, ready-work-ranking, regression-plan-newcomer, search-entity-filters, search-fuzzy-unicode, search-group-sort) — то есть дефект воспроизводится в каждой свежей UX-сессии.

## Причина (проверено по коду и состоянию машины)

Определения epic-групп хранятся не в проекте, а в пользовательском XDG state: internal/state/groups_store.go строит путь stateDirectory()/tasking/groups (на этой машине ~/.local/state/tasking/groups/groups/*.json, где лежат GRP-01MAS6YP4FM6KBJ39FZM1GR9T1 «Research renamed renamed» и GRP-01MAS78VT52E8TG9SCFS27Z589 «Research», созданные 2026-12-26). UX-драйвер изолирует корень проекта, конфигурацию и session state (TSK-01MA25V5VEJF1H2D0DWD39M9BS: «не изменять XDG-переменные процесса», «session state не записывается»), но ЧТЕНИЕ групп из пользовательского XDG state не изолируется — пользовательские группы протекают в изолированное дерево с пустыми членствами (счётчики 0, эпик попадает в «Ungrouped»).

## Влияние

- Дерево каждого изолированного UX-проекта показывает чужие группы — сессии не воспроизводимы между машинами/пользователями, а baselines фиксируют машинно-зависимый вид.
- compare/replay двух запусков на одной машине не ловит это как регрессию (одинаково «грязно»), но на другой машине baseline расходится.
- Пользователь, создавший группы, видит их в «чужом» временном проекте UX-сессии.

## Предлагаемое решение (обсудить при взятии)

- В исследовательском конструкторе App подменять источник групп: пустой GroupStore на временном каталоге (по образу изоляции session state) либо флаг «игнорировать пользовательские группы» в research-зависимостях; решить, должно ли реальное приложение продолжать читать группы из XDG.
- Проверить другие глобальные чтения из XDG state в UX-сессии (groups_store.lock, memberships) на тот же класс протечки.
- Регрессионный тест: пользовательский XDG state с группой + UX-сессия на фикстуре без групп → дерево не содержит секции группы.
- После исправления: baselines, содержащие фантомные строки, обновить из свежих finished-прогонов (массовая операция по правилам AGENTS.md: tasking_server_info на server_stale, перезапуск MCP-процесса).

## Доказательства

- Снапшоты шагов RPT-01MB0BPKSFM190A7MGJJRE1348 (шаг 1, controls.main.entities.text: строки «Research renamed renamed · 0» и «Research · 0»).
- ~/.local/state/tasking/groups/groups/{GRP-01MAS6YP4FM6KBJ39FZM1GR9T1,GRP-01MAS78VT52E8TG9SCFS27Z589}.json.
- internal/state/groups_store.go:23 (путь каталога групп в XDG state).
