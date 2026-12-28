---
schema: 1
id: SUB-01MAXY63Z5YWZW53G2B6X9K8JN
kind: subtask
title: Инвентаризация страниц и реальных горячих клавиш
priority: 20
parent: TSK-01MAXWCY8CS87B6ZSFNQY50EDR
result: |-
    Инвентаризация завершена без изменения кода.

    СТРАНИЦЫ И РЕАЛЬНЫЕ КЛАВИШИ

    Общее: main использует ActionRegistry (дерево Up/Down/Left/Right/Space, u/n/+/-, Ctrl+Left/Right, [/], d/b, Insert/Enter/m/x/Delete, G/R/M/D, t/T/r/s/v/o/l/U, A/P/W при configured agents, /, ?, q). На остальных страницах Ctrl+C работает всегда, q только когда focus не принимает текст. tview даёт формам Tab/Backtab/Enter, спискам Up/Down/Enter, scrollable views arrows; эти стандартные клавиши должны отображаться только в соответствующем focus/состоянии.

    Core:
    - entity-form, group-form, epic-group-form, agent-editor, logic-create, logic-rename: Esc + form Tab/Backtab/Enter; logic-goto: Esc и Enter в input.
    - dependencies: Esc, Enter/a add, r remove, Down из filter, Tab/Backtab между filter/candidates/current.
    - ready/documents/document: Esc, Enter в list; search: Esc, Tab/Down/Enter из query, Tab/Backtab по controls/results, Enter открывает result; diagnostics: Esc/r; trash/group-trash: Esc, Enter/r restore.
    - settings: Esc, Tab/Down, Backtab, Up на buttons, Enter для controls/buttons.
    - agent-selection/blocked-work: Esc, Enter в selection; agent: Esc, Ctrl+X cancel, Ctrl+R reconnect, Enter send; agent-permission: modal arrows/Tab/Enter/Esc.
    - help: Esc/? close.

    Logic:
    - logic: Ctrl+Shift+S, Esc, r, n, R, /, d, p, x, Ctrl+P, Enter.
    - logic-file: Ctrl+Shift+S, Alt+Left/Right, Esc, Tab/Backtab buffers, Ctrl+P, r, c, C, p, o, x, g; outline Enter.
    - logic-editor: аналогично без c/C, плюс Ctrl+S, Ctrl+G, Ctrl+Z/Y; Tab/Backtab buffers.
    - logic-diff: Esc, p, d, n/N, c/C.
    - logic-diagnostics: Alt+Left/Right, Esc, Enter, f, r; logic-reference: Alt+Left/Right, Esc, Enter.
    - logic-quick-open/logic-search: Esc, Enter в input/list; search также Ctrl+D.
    - logic-external/logic-unsaved/logic-rename-confirm: modal arrows/Tab/Enter/Esc.

    Regressions:
    - regressions: Esc, Insert, Enter, Delete, v, u, ?, Tab/Backtab.
    - regression-plan: Esc, Delete, e, r, h, u, ?.
    - regression-plan-form: Esc, Ctrl+P, Tab/Backtab, ?, n, Enter, Ctrl+D, Delete, Ctrl+Up/Down.
    - regression-case-form: Esc, ?, form Tab/Backtab/Enter.
    - regression-run: Esc, Tab/Backtab, ?, p/f/b/s, n; regression-run-summary: Esc/Ctrl+S.
    - regression-run-history/detail: Esc, ?, Enter в history.
    - regression-plan-form-preview: Esc/Ctrl+P; delete/confirm/conflict/run-confirm overlays: modal arrows/Tab/Enter/Esc.

    UX/resources:
    - ux-resources: Insert, Esc, Enter, v вне filter, Down из filter, Up на первом list item.
    - ux-relations и dynamic ux-report-*: Esc, Enter в relations; ux-baseline: Esc, p/s/b/u/r/c.
    - ux-baseline-save: Esc, Ctrl+S, Down/Up между filter/list, c на list; ux-compare: Esc, Down/Up, Enter на list; ux-replay/ux-report: Esc.
    - persona-form: Esc, Ctrl+P/D/T, Tab/Backtab, n/Delete/Ctrl+Up/Down на goals; scenario-form: Esc, Ctrl+P/F/K/T/D; criteria-form и fixture-form: Esc, Ctrl+D, Tab/Backtab, n/Delete/Ctrl+Up/Down на list.
    - persona/scenario-preview: Esc/Ctrl+P; smoke-issues: Esc/Enter; smoke-pick: Esc/s; smoke: Enter/Esc.
    - resource editor: Ctrl+S/P/D/X, Esc; resource-conflict: Ctrl+R/Ctrl+O (Esc сейчас не обрабатывается); resource-preview: Esc/Ctrl+P; resource-save: Ctrl+S/Enter (Esc сейчас не обрабатывается); resource-confirm, persona-save-confirm, scenario-save-confirm, ux-baseline-save-confirm: modal arrows/Tab/Enter/Esc.

    FOOTER И OVERLAYS
    Локальные key Footer найдены у ready, documents, logic list/editor/diff/diagnostics/reference/search/quick-open, diagnostics, dependencies, trash/group-trash, settings, regressions browser/run/history/summary, resource editor/conflict/save, UX resources/relations/baseline/baseline-save/compare/replay/report, agent и smoke screens. Они дублируют StatusView и местами расходятся с обработчиками. resource-conflict/resource-save — полноценные pane pages; modal logic-external/logic-unsaved сейчас имеют mode.*, хотя семантически являются transient и должны быть переведены в transientModePages. Динамические save-warning pages покрываются вызовами persona/scenario-save-confirm.

    ВЫБРАННЫЙ ДИЗАЙН
    1. ActionRegistry/ScreenBinding — единственный источник метаданных клавиш; StatusView — единственный renderer key hints. Локальные Footer не содержат дублирующих инструкций; не-ключевой статус допускается.
    2. Добавить HintsFor(frontPage): обычные Action показываются только на main (их Handle всё равно вызывается только там), ScreenBinding фильтруются по фактической front page, состоянию и focus. Hints() остаётся main-совместимой обёрткой. setMode сохраняет mode/header, но hints вычисляет по Pages.GetFrontPage и обновляет на page switch/key/focus change.
    3. Все формы получают Tab/Backtab, Enter и Esc; Ctrl+S только где реально обработан. Ctrl+C глобален, q показывается только при не-текстовом focus. Help использует тот же контекстный снимок.
    4. Каждый transient overlay показывает собственные Enter/Tab/Backtab/Esc и нужную кнопку, а не подсказки нижележащей страницы; mode/header остаются нижележащими. Все modal pages, включая logic-external/logic-unsaved, классифицируются единообразно.
    5. Контрактный тест использует таблицу page→constructor→expected bindings→focus variants и реальные InputHandler на 120×40/80×24; отдельные cases для deleted/read-only/transient.

    Проверка существующего скана страниц: `go test ./internal/tui -run 'TestModeKeysCoverEveryPage|TestSetModeLocalizedAndTransientOverlays' -count=1` прошёл. Git-коммит результата создаётся завершением этой подзадачи.
created_at: 2026-12-28T09:02:29.861092858Z
updated_at: 2026-12-28T09:07:57.038641279Z
completed_at: 2026-12-28T09:07:57.038641279Z
reopened_at: null
deleted_at: null
---

Составить полный список front pages, форм и transient overlays, их обработчиков и локальных Footer; зафиксировать в результате подзадачи выбранный дизайн единых контекстных подсказок и поведение transient-модалок. Код не менять.

<!-- tasking-decompose:fingerprint=404b54dc97cb8d8a49af9a79b44ac7fb45a28296ac235f1779402132ecffb670:index=0 -->
