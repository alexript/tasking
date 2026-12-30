---
schema: 1
id: SUB-01MAY4S7SB670DY3F8NBJCQ6F7
kind: subtask
title: Записи, документация и baselines дерева
priority: 40
parent: TSK-01MAXZEVXX0AXWNYSPJW14MHKY
depends_on:
    - SUB-01MAY4S7SB670DY3F8N8ET65RY
result: |-
    Выполнено. Docs закоммичены отдельным коммитом `docs: document main tree fixed column layout and status markers`; baselines перезаписаны через `tasking_ux_save_baseline` сервером на нестейлом бинарнике (авто-коммиты сервера `d54698a`, `1599510`, `1ff554f`).

    ## 1. Docs и ссылки
    - `docs/keyboard-controls.md`: добавлен абзац о новой геометрии дерева главного экрана — дерево и названия слева без префиксных колонок; справа фиксированные позиции `p<приоритет>` + трёхбуквенный kind (`EPI/STO/TSK/SUB/BUG`) + трёхбуквенный state (`OPN/RDY/BLK/DON/DEL`, `UNK` для прочего), например `p20 TSK RDY`; маркеры всегда английские (без l10n), сохраняют семантические цвета kind/state, без Nerd Font иконок; горизонтальная прокрутка Left/Right двигает только область названия; подсветка выделенной строки — на всю ширину до вертикального скроллбара; предсказуемая деградация при сужении: full (priority + kind + state) → compact (priority + kind) → minimal (kind only); поведение `main.entities` в UX-снимках (`value` = ID выбранной сущности, `text` = развёрнутые узлы). Состав режимов сверен с кодом `internal/tui/app.go:515-520` и `tree.go:columnLayout`.
    - Ссылки проверены скриптом: все 7 GIF, упомянутые в `README.md` и главах `docs`, существуют по относительным путям (`docs/images/demo.gif`, `navigation.gif`, `settings.gif`, `logic.gif`, `entity-lifecycle.gif`, `regression-plans.gif`, `ux-resources.gif`); множества `*.tape` и `*.gif` в `docs/images` совпадают один в один (7 = 7).

    ## 2. tape/GIF
    Затронутые main-screen записи (как минимум demo и navigation, а также остальные) уже перезаписаны на актуальном HEAD, включающем коммит геометрии дерева `a6ba711` и все последующие правки TUI, в рамках задачи `TSK-01MAXYQKF9SZD19RGG8MFC4V7S` (коммит `9e0fd66`, 30.12). Кадры проверены в той задаче и повторно в этой: в `demo.gif` и `navigation.gif` видна новая строка дерева вида `╰──Projects … p20 STO OPN` — дерево слева, priority и фиксированные маркеры справа. Повторная перезапись без изменений кода дерева с момента съёмки не требуется.

    ## 3. UX baselines (fresh finished runs, server_stale, replay/compare)
    - Проверка перед прогонами: `tasking_server_info` показал `server_stale=true` (из-за предыдущего docs-коммита вне `.tasking/`). Бинарник MCP-процесса (`/home/alexript/go/bin/tasking`, найден через `/proc/<pid>/exe`) пересобран (`GOBIN=/home/alexript/go/bin go install .`) и процесс перезапущен через `kill -TERM` по AGENTS.md. После рестарта `server_stale=false` (`server_commit=f856e00`). Все последующие replay и `tasking_ux_save_baseline` прошли с `server_stale: false` (флаг `allow_stale_server` не использовался).
    - Аудит всех 21 baselines на наличие СТАРОГО формата строк дерева (`kind · state` в `before`-снимках `main`) выявил ровно 4:
      - `tree-navigation` и `delete-confirm-cancel` — не закреплены за другими открытыми задачами → обновлены здесь (см. ниже).
      - `ready-work-empty-refresh` — уже закреплён за отдельной открытой задачей `TSK-01MB0JJDXG875MG2X00JSRDJR4` («Перезаписать устаревший baseline ready-work-empty-refresh»), поэтому здесь не тронут во избежание дублирования/конфликта.
      - Остальные baselines с главным деревом (`change-theme`, `complete-reopen-hierarchy`, `create-first-task`, `dependencies-*`, `dependency-readiness`, `find-and-edit-task`, `grouping-newcomer`, `move-entity`, `search-*`, `settings-display`) уже содержат новые маркеры (`new_rows > 0, old_rows = 0`) — не тронуты, т.к. затронутые уже обновлены ранее.
      - `tree-layout-scrolling` (25.12) хранил старый формат baseline без встроенных снимков (`before`/`initial_snapshot` отсутствуют) и специализируется на прокрутке/раскладке дерева — тоже обновлён из свежего чистого replay на новом формате (теперь все `before`-снимки на месте).

    Перезаписанные 3 baselines из свежих finished-replay прогонов на нестейлом сервере и последующая проверка (новый replay + `tasking_ux_compare`):
    1. **tree-navigation**: baseline записан из fresh replay `RPT-01MB3M6JVYNW1PJXWZKAETN3RW` (`goal_achieved=true`, 12/12 критериев совпали со старым baseline). Контрольный replay нового baseline → `RPT-01MB3M8PBJ7RM2C9WZK56Y9Z99` (`goal_achieved=true`, все 12 критериев `same=true`). `tasking_ux_compare(tree-navigation, RPT-01MB3M8PBJ7RM2C9WZK56Y9Z99)`: `new=[]`, `regressed=[]`, `fixed=[]`, `incompatibilities=[]`, `delta` по всем метрикам = 0 (`goal_changed=false`).
    2. **tree-layout-scrolling**: baseline записан из fresh replay `RPT-01MB3M6W5NHEH98Z5TSRYANPDN` (`goal_achieved=true`, 11/11 критериев `same=true`). Контрольный replay → `RPT-01MB3M8Q6342XRR4DS2DT2B3V6` (`goal_achieved=true`, 11/11 `same=true`). `tasking_ux_compare`: `new=[]`, `regressed=[]`, `fixed=[]`, `incompatibilities=[]`, все `delta` = 0.
    3. **delete-confirm-cancel**: baseline перезаписан из fresh replay `RPT-01MB3M771913JXPF1NRBPCH4TV` (10/10 критериев совпадают с прежним baseline: 9 achieved=true и 1 ранее существовавший failed критерий `neighbor_selected_after_delete`, при котором `goal_achieved=false` сохранялся и в исходном baseline с 26.12 — поведение сценария здесь не менялось). Контрольный replay → `RPT-01MB3M8QK24RA9QZGH9PEJKJJE` (10/10 критериев `same=true`). `tasking_ux_compare`: `new=[]`, `regressed=[]`, `fixed=[]`, `incompatibilities=[]`, `delta` = 0, единственные `unchanged` — 2 прежние одинаковые rule-находки `destructive_action_without_clear_confirmation`, присутствовавшие в исходном baseline.

    После обновления в проекте не осталось unowned-baselines со старым форматом строк дерева (кроме `ready-work-empty-refresh`, у которого есть собственная открытая задача).

    ## 4. Стандартные проверки
    Пройдены полностью: `go test ./...`, `go test -race ./...`, `go vet ./...`, сборка бинарника (`go build -o /tmp/tasking-build-check .`, временный файл удалён), `git diff --check` чист. Покрытие: `go test -covermode=atomic -coverprofile=coverage.out ./...` + `scripts/check-coverage.sh coverage.out` → **Total coverage: 85.1% (minimum: 60.0%)**, `coverage.out` после проверки удалён. Новых строк l10n нет.
created_at: 2026-12-28T10:57:47.819872815Z
updated_at: 2026-12-30T14:07:12.343794149Z
completed_at: 2026-12-30T14:07:12.343794149Z
reopened_at: null
deleted_at: null
---

Обновить docs и ссылки, затронутые tape/GIF как минимум demo/navigation и остальные main-screen записи; обновить затронутые UX baselines из fresh finished runs через tasking_ux_save_baseline с проверкой server_stale, выполнить replay/compare и стандартные проверки.

<!-- tasking-decompose:fingerprint=4e7f2cf28d1554a483b59e9aa75d28bf6f672d4034a12b2aa5faa5af4750dda4:index=2 -->
