---
schema: 1
id: SUB-01MB3CJDB1NKZ7B04TK4GC2E25
kind: subtask
title: Отчёт контраста и решения по исправлениям тем
priority: 30
parent: TSK-01MAXWHYK20ANBQYV72D6H8TVZ
depends_on:
    - SUB-01MB3CJDB1NKZ7B04TK3KKFPRV
result: |-
    Полный отчёт и все решения зафиксированы и приложены к родительской задаче:

    - Связанный Markdown-документ **`DOC-01MB3DCTYJCRZX8CSJFS0H71P2`** («Отчёт контраста тем оформления: матрица, предложенные значения и решения») на `TSK-01MAXWHYK20ANBQYV72D6H8TVZ` — содержит полную таблицу «тема × пара × контраст до × где встречается × предложенное значение», таблицу 16 целевых пар с проверенными min ratio по каждой теме после правок, обоснования выбора оттенков и готовый YAML для Ocean. Читать через `tasking_document_get`.
    - Описание родительской задачи `TSK-01MAXWHYK20ANBQYV72D6H8TVZ` обновлено разделом «Приложенный отчёт и согласованные решения» со ссылкой на документ и кратким списком решений. Автокоммиты сервера Tasking фиксируют документ и обновление задачи (коммит результата — этот `tasking_complete`).

    Ключевые решения (все численно проверены временными Go-прогонами через `contrastRatio`, probe-файлы удалены, рабочее дерево кода чистое):

    1. **Палитра (`internal/theme/theme.go`)** — только эти изменения:
       - `Default()`: `Styles.TertiaryTextColor = tcell.ColorGray` (#808080, на #000000 = 5.32); `dark` наследует от Default; `light` явно задать `Styles.TertiaryTextColor = tcell.ColorGreen` (сохраняет текущий #008000 с ratio 5.14). `defaultStyles` глобально НЕ менять — иначе затронется light.
       - Catppuccin общий литерал: `TertiaryTextColor = flavor.Overlay2()` для frappe (#949cbb → 4.53), macchiato (#939ab7 → 5.29), mocha (#9399b2 → 5.81); в ветке `latte` перекрыть `TertiaryTextColor = flavor.Subtext1()` (#5c5f77 → 5.53, т.к. Subtext0 у latte только 4.37; побочный эффект — Tertiary совпадёт по hex с Latte Muted Subtext1, это сознательный компромисс из палитры).
       - Latte ветка: `Accent = flavor.Mauve()` (#8839ef → 4.79 на Base) и `GraphicsColor = flavor.Mauve()` (#8839ef → 4.79).
       - Light: `GraphicsColor = tcell.ColorTeal` (#008080 → 4.77 на белом).
       - `InverseTextColor` НЕ менять: реальное единственное место её рисования — focused standalone `NewButton` с фоном `PrimaryTextColor` (`InverseText on PrimaryText` проходит 7.06–21.00 во всех темах); гипотеза Inverse on ContrastBg опровергнута. `Button*` цвета не меняются.

    2. **Выбор цвета в TUI (`internal/tui`)** — три правки, без которых палитрой не решить:
       - `tree.go:130-135` выбранная строка дерева: из `node.GetSelectedTextStyle().Decompose()` брать ОБА цвета `style.Foreground(fg).Background(bg)` (сейчас меняется только bg, поэтому inline-теги маркеров/группы оставляют низкий контраст на MoreContrastBg). Цикл идёт по всей строке от inner x до right — накрывает и fixed-колонки, и inline-теги подписи group. После правки рисуется пара `PrimaryText on MoreContrastBg` (min 4.68).
       - `RegressionPlanForm.Cases` selected fg: `SetSelectedTextColor(Styles.PrimitiveBackgroundColor)` вместо `Highlight` в `regression_plan_form.go:58` и `presentation.go:205` — выравнивает с обычным List selection (`PrimitiveBg on PrimaryText`, min 7.06).
       - `logicEditorField.highlightLisp` (`lisp_highlight.go:63-65`): перед перекраской делать `_, bg, _ := style.Decompose()` и менять fg на `lispTokenColor` только когда `bg == f.editor.app.ColorTheme.Styles.PrimitiveBackgroundColor` (ячейки выделения с bg `PrimaryTextColor` оставлять со штатным fg выделения — `PrimitiveBg on PrimaryText` min 7.06; вне выделения подсветка полностью работает). Это устраняет N3 (Primary on Primary = 1.00) и N15b–N20, которые палитрой не лечатся.

    3. **Guard-тест и общий список пар**:
       - Общий неэкспортируемый список **16 фактических пар** `textContrastPairs(t Theme)` (точный состав в разделе 3 документа отчёта) использовать для загрузки пользовательских тем; WCAG функцию `contrastRatio` перенести из `theme_test.go` в production-файл `internal/theme`, чтобы loader и тест использовали одну реализацию.
       - В `TestBuiltinControlContrast` оставить все 15 старых строк и обе не-ratio проверки и дописать к существующему slice только **7 genuinely-new строк** (без дублей): `text/plain` (Primary/Primitive), `text/secondary` (Secondary/Primitive), `accent/data` (Accent/Primitive), `graphics/kind` (Graphics/Primitive), `tertiary/text` (Tertiary/Primitive), `selection/row` (Primitive/Primary), `button/standalone-focus` (Inverse/Primary). После правок выше все они >= 4.77 кроме `accent/data` 4.79 и др. — точные min в таблице документа (общий min по всем 16 = 4.53).
       - Рекомендован SimulationScreen-тест в `internal/tui` на реальные fg/bg ячеек после выбора строки дерева / выбора кейса / выделения в logic editor.

    4. **Пользовательские темы — решение: отклонять ошибкой при загрузке** (`loadFile` перед return custom):
       - Проверять итоговую `custom` структуру (после наследования от Default) по 16 фактическим парам с порогом 4.5:1, дедуплицируя по неупорядоченной hex-паре цветов на тему.
       - Возвращать один агрегированный `error`, содержащий **имя темы** (и path), и по каждой проваленной паре **имя пары, hex fg, hex bg и ratio** (например `tertiary/text: fg=#... on bg=#... ratio=4.44 (need >=4.5)`). Без silent accept.
       - Не проверять при загрузке пользовательских тем не-рисуемые legacy-пары `selector`/`selector/options` и не-ratio инвариант `ButtonBackground != ContrastBg`.
       - Путь показа пользователю уже существует: `app.go:167-170` при ошибке берёт `Builtins()` (Default), сохраняет `themeErr` (`resolveAppTheme`) и выводит его через `app.setError(themeErr)` в Status — приложение не падает. UX `NewUXApp` получает ошибку из `loadUXFixtureThemes`.
       - В шаге 3 обновить произвольные низкоконтрастные цвета в фикстурах тестов/сценария (точные значения и новые assert'ы расписаны в разделе 4 документа): `theme_test.go` priority-тесты (accent, muted + строка assert Muted, primary-text), `TestSystemThemePriorityFollowsXDGDirectoryOrder` accent + assert; `settings_test.go:399` (`highlight` `#112233` → светлый контрастный); `ux_app_test.go:304` (`accent` → `#66c0d0`); `.tasking/ux/scenarios/change-theme.yaml` Ocean content добавить `muted: '#909090'`, `tertiary-text: '#909090'`, `more-contrast-background: '#283848'`, `error: '#ff6b6b'` (проверено — все 16 пар Ocean проходят).

    5. **Обоснованные исключения и отдельные записи**:
       - Markdown CodeBlock сторонняя палитра chroma (не семантический Theme и вне исходного перечня матрицы) вынесена в задачу **`TSK-01MB3DB2MMGMFF3MG7J1CSBEK7`** с точными замерами провалов monokai/pygments — в эту цепочку не включать. Inline Code и базовый текст CodeBlock уже покрываются проходящими парами `focus/marker` и `field/display`.
       - Перезапись Error-цвета label фокусной формой вынесена в баг **`BUG-01MB3DB33C4KEH5KZ387SZVBZQ`** (пара `Error on PrimitiveBg` при этом уже проверяется и проходит).
       - Disabled standalone InputField на `tcell.ColorDefault` фоне терминала не имеет фиксированного hex (обосновано в отчёте); графика рамок/линий — не текст (порог 4.5 применяется только к текстовым парам).

    Следующая подзадача декомпозиции — применение правок палитры/TUI и расширение guard-теста — полностью разблокирована и имеет точный перечень правок.
created_at: 2026-12-30T11:50:04.897945883Z
updated_at: 2026-12-30T12:05:27.853422201Z
completed_at: 2026-12-30T12:05:27.853422201Z
reopened_at: null
deleted_at: null
---

По матрице шага 0 сформировать полный отчёт «тема × цветовая пара × контраст × где встречается × предложенное значение» (приложить в result и/или связанным Markdown-документом Tasking на эпике/истории родителя) и приложить ссылку/текст к родительской задаче через описание подзадачи/результата. Для каждого провала подобрать минимальное значение из той же палитры темы (Subtext/Overlay/Surface), сохраняя характер темы и порог 4.5:1, с обоснованием возможных декоративных исключений. Зафиксировать решение по пользовательским темам: формат и точка диагностики при загрузке в internal/theme/load.go (сообщение с именем темы и конкретной парой, отклонять или предупреждать — обосновать с учётом критерия «диагностируются при загрузке» и совместимости).

<!-- tasking-decompose:fingerprint=e7a9b6b2ddbf0df7645f00e6e70b90d638fb80284e52358d05468ea02c2588ca:index=1 -->
