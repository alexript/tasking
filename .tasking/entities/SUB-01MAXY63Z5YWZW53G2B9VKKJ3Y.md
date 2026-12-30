---
schema: 1
id: SUB-01MAXY63Z5YWZW53G2B9VKKJ3Y
kind: subtask
title: Контекстные подсказки форм и остальных экранов
priority: 40
parent: TSK-01MAXWCY8CS87B6ZSFNQY50EDR
depends_on:
    - SUB-01MAXY63Z5YWZW53G2B8P0QXP4
result: |-
    Реализованы контекстные ScreenBindings для всех групп экранов в коммите ca6bac0 (`feat(tui): contextual key hints for all forms, pages, and modals`).

    Что сделано:
    - Единый источник метаданных — ScreenBinding с явным `Pages` (добавлена поддержка trailing `*` префикса для динамических `ux-report-*`) и `Available` только для состояния/фокуса; legacy-привязки без `Pages` больше не остались в логике, документах и регрессиях.
    - Общие группы: формы (Tab/Backtab switch focus, Enter activate, Esc cancel) и все transient-модалки (Tab/Backtab, Enter select, Esc cancel). `logic-external` и `logic-unsaved` переведены в `transientModePages`; их `mode.*` ключи удалены из всех 9 локалей через `localetl`.
    - Core: entity/group/epic-group/agent формы, logic-create/rename/goto, ready, dependencies, search, diagnostics, trash/group-trash, settings, agent-selection, blocked-work, agent, help; documents переведены на явные `Pages`.
    - Logic: существующие привязки собраны в `logicScreenBindings` с явными `Pages` и дополнены реально работающими `Ctrl-P` quick-open, `Enter` open, `g` definition, `Ctrl-Z/Y` undo/redo, клавишами diff (`p`, `d`, `n/N`), `f` фильтра диагностики, контекстным `Enter` в reference/quick-open/search и outline `Enter`. Формы logic-create/rename/goto получили общие form-привязки.
    - Regressions: расширены `regression-plan-form` (Tab focus, `?` help по фокусу), добавлены `regression-case-form`, `regression-plan-form-preview` (`Esc/Ctrl-P close`), `regression-run-history` (`Enter`, `Esc`, `?`), `regression-run-detail`, `regression-run` Tab/Backtab и условный `?`; уточнены фокус-предикаты `Enter open`, `p/f/b/s`, `n`. Все 4 regression transient-модалки показывают собственные клавиши, а не экран под ними.
    - UX/resources: `ux-resources`, `ux-relations`, `ux-report-*`, `ux-baseline`, `ux-baseline-save` (включая `Ctrl-S` и фокусные `c`/`Enter`), `ux-compare`, `ux-replay`, markdown `resource` (`Ctrl-S/P/D/X`, `Esc`, без Tab-навигации — Tab вставляет табуляцию), `resource-conflict` (включая рабочий `Esc back`), `resource-preview`, `resource-save` (Ctrl-S/Enter save, Esc revert), формы persona/scenario/criteria/fixture, previews и smoke screens.
    - Локальные футеры: удалены все чистые key-hint строки/поля Footer (core, logic, regressions, UX, resource editor/conflict/save). Сохранены только строки не-ключевого статуса/предупреждений и справочных правил; из смешанных `regression_case_form_hint`, `criteria_hint`, `fixture_hint` и smoke-pick подписи убрана повторяющаяся легенда клавиш через `localetl` (9 локалей, `validate` OK). Добавленные общие метки `action.*` локализованы на все 9 локалей через `localetl`.
    - Найден и исправлен дедлок механизма `hintsProvider` (`BUG-01MB3AX1PH1XTDJ1NK2FCTR66N`): `Available()` больше не вызывает блокирующий `Application.GetFocus()` внутри `StatusView.Draw` (используется виджетный `HasFocus()`), добавлен регрессионный тест `TestStatusHintsFocusPredicatesDrawUnderApplicationLock`. Баг закрыт отдельным результатом.

    Тесты: новый `internal/tui/screen_bindings_test.go` проверяет группы экранов через реальную маршрутизацию клавиш, отсутствие дублей видимых клавиш на одной front page, transient-изоляцию модалок и отсутствие дедлока при `ForceDraw`; существующие тесты футеров/геометрии согласованы с новой разметкой. Прошли `go test ./...`, `go test -race ./...`, `go vet ./...`, `go build .`, `localetl validate`; покрытие 85.0% (минимум 60%). MCP-сервер перед работой пересобран, `server_stale=false`.

    По плану декомпозиции перезапись затронутых tape/GIF и UX-baselines, а также итоговое обновление docs/keyboard-controls.md отнесены к выделенной последней зависимой подзадаче `SUB-01MAXY63Z5YWZW53G2BC240VFT` (после контрактного теста `SUB-01MAXY63Z5YWZW53G2BA6RE088`), чтобы не перезаписывать записи и baselines дважды до стабилизации контракта подсказок. Внимание для следующей подзадачи: у ScreenBinding.Label сейчас стартовая локаль (как и раньше) — при живом переключении языка labels обновляются только для Action, это стоит учесть в локализационной подзадаче.
created_at: 2026-12-28T09:02:29.861092858Z
updated_at: 2026-12-30T11:36:21.032831782Z
completed_at: 2026-12-30T11:36:21.032831782Z
reopened_at: null
deleted_at: null
---

Зарегистрировать реальные клавиши для всех форм, редакторов, страниц и overlays по инвентаризации: Tab/Backtab, Enter, Esc, Ctrl+S где поддерживается; transient-модалки согласовать с выбранным дизайном. Добавить тесты групп экранов.

<!-- tasking-decompose:fingerprint=404b54dc97cb8d8a49af9a79b44ac7fb45a28296ac235f1779402132ecffb670:index=2 -->
