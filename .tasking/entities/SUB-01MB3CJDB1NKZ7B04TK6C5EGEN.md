---
schema: 1
id: SUB-01MB3CJDB1NKZ7B04TK6C5EGEN
kind: subtask
title: Правка значений встроенных тем и расширение guard-теста контраста
priority: 40
parent: TSK-01MAXWHYK20ANBQYV72D6H8TVZ
depends_on:
    - SUB-01MB3CJDB1NKZ7B04TK4GC2E25
result: |-
    Применены согласованные в отчёте `DOC-01MB3DCTYJCRZX8CSJFS0H71P2` значения палитры, правки выбора цветов в TUI и расширение guard-теста. Коммит кода: **`5979c20`** (`feat(theme): raise text and selection contrast to WCAG 4.5`); коммит результата подзадачи — этот вызов `tasking_complete`.

    Что изменено:
    1. Палитра (`internal/theme/theme.go`):
       - `defaultStyles.TertiaryTextColor = tcell.ColorGray` (#808080 — для default и dark; `Default().Styles == defaultStyles` в TestBuiltins сохранено), light явно переопределён на `tcell.ColorGreen` (#008000, 5.14).
       - Catppuccin литерал `TertiaryTextColor = flavor.Overlay2()` (frappe 4.53, macchiato 5.29, mocha 5.81), в ветке latte — `flavor.Subtext1()` (5.53).
       - Latte `Accent` и `GraphicsColor` переведены с Blue на `flavor.Mauve()` (#8839ef, по 4.79 на Base). Light `GraphicsColor` — с DarkCyan на `tcell.ColorTeal` (#008080, 4.77).
       - `InverseTextColor` и `Button*` не менялись.
    2. Выбор цвета в TUI:
       - `internal/tui/tree.go` при отрисовке выбранной строки теперь берёт из `node.GetSelectedTextStyle().Decompose()` и `Foreground`, и `Background` — fixed-колонки и inline-теги основной подписи (включая group-узлы) приводятся к контрастному `selectedTextStyle` вместо перекраски только фона.
       - `RegressionPlanForm.Cases` `SetSelectedTextColor` теперь `Styles.PrimitiveBackgroundColor` в `regression_plan_form.go` и `presentation.go` (выделение как у стандартных List).
       - `logicEditorField.highlightLisp` не перекрашивает графемы внутри активного диапазона выделения (`HasSelection()` + `GetCursor()`, работает и с произвольным `SetSelectedStyle`); выделенные ячейки сохраняют контрастный стиль выделения `PrimitiveBg on PrimaryText`, вне выделения подсветка токенов прежняя. Существующий `TestLogicEditorHighlightsLispWithTheme` обновлён на проверку сохранения selection style внутри выделения (и проверяет цвета токенов вне выделения).
    3. Общий модуль и guard-тест:
       - Новый `internal/theme/contrast.go`: `contrastRatio` перенесён в production из `theme_test.go` (тест вызывает ту же функцию), добавлены `textContrastPair` и `textContrastPairs(t Theme)` со всеми 16 фактическими парами — готовый общий список для шага 3 (валидация пользовательских тем в `load.go`).
       - `TestBuiltinControlContrast` сохранил все 15 прежних строк и две не-ratio проверки и дополнен ровно 7 новыми парами (`text/plain`, `text/secondary`, `accent/data`, `graphics/kind`, `tertiary/text`, `selection/row`, `button/standalone-focus`) без дублирования уже проверяемых пар — проходит порог 4.5:1 во всех 7 темах.
       - Новый SimulationScreen-тест `internal/tui/contrast_render_test.go` (`TestRenderedSelectionContrastForBuiltinThemes`) для всех 7 встроенных тем читает фактические цвета ячеек после Draw и проверяет: на выбранной строке дерева каждый глиф в паре fg/bg `PrimaryText`/`MoreContrastBg` (ratio >= 4.5), выбранный главный текст `Cases` в `PrimitiveBg`/`PrimaryText` (>= 4.5), невыделенный keyword lisp рисуется `Accent` на `PrimitiveBg` (>= 4.5), а выделенные символы строки в lisp остаются в стиле выделения (>= 4.5). Проверка содержимого/раскладки подтверждает, что текст не сдвигается, меняются только стили fg/bg.

    Стандартные проверки: `go test ./...`, `go test -race ./...` (все 21 пакет), `go vet ./...`, `go build .` прошли; покрытие 85.1% (минимум 60%). Новых строк l10n нет.

    GIF/tape и UX-baselines в этой подзадаче не перезаписывались — они выделены в финальную подзадачу `SUB-01MB3CJDB1NKZ7B04TKBD5GK3J` цепочки (после валидации пользовательских тем шага 3, которая также обновит Ocean fixture сценария `change-theme`). Следующая подзадача `SUB-01MB3CJDB1NKZ7B04TK9BCHRSY` теперь разблокирована.
created_at: 2026-12-30T11:50:04.897945883Z
updated_at: 2026-12-30T12:17:19.436612597Z
completed_at: 2026-12-30T12:17:19.436612597Z
reopened_at: null
deleted_at: null
---

Применить согласованные в шаге 1 минимальные значения во встроенных темах (internal/theme, включая TertiaryTextColor и latte Accent — только если они входят в фактическую матрицу провалов) и при необходимости скорректировать неправильный выбор цвета в TUI. Расширить TestBuiltinControlContrast / тот же guard-тест полной матрицей «текст-на-фоне» данных и семантических цветов без дублирования уже проверяемых пар, порог 4.5:1 для всех 7 встроенных тем. Проверить личное видение через SimulationScreen для затронутых экранов; стандартные test/vet/build. GIF/baselines — в финальном шаге 4.

<!-- tasking-decompose:fingerprint=e7a9b6b2ddbf0df7645f00e6e70b90d638fb80284e52358d05468ea02c2588ca:index=2 -->
