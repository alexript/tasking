---
schema: 1
id: SUB-01MB3CJDB1NKZ7B04TK3KKFPRV
kind: subtask
title: Матрица использования текстовых цветов и замер контраста
priority: 20
parent: TSK-01MAXWHYK20ANBQYV72D6H8TVZ
result: |-
    Фактическая матрица «текст-на-фоне» построена и измерена для всех 7 встроенных тем. Код поведения не менялся: измерение выполнено временным Go-тестом в `internal/theme` (пакет `theme`, повторно использующий ровно ту функцию `contrastRatio`, что и `TestBuiltinControlContrast`, `theme_test.go:237-255`: WCAG 2.1 sRGB linearization порог 0.04045, коэффициенты 0.2126/0.7152/0.0722, ratio=(Lmax+0.05)/(Lmin+0.05), порог 4.5:1) по `Builtins().List()`, а ключевые пары дополнительно подтверждены чтением цветов реальных ячеек `SimulationScreen` после `Draw` (`tcell.Screen.GetContent` → `style.Decompose()`). Временные probe-файлы удалены, `git status` чист (коммит результата — коммит завершения подзадачи Tasking).

    ## 1. Фоны и значения семантических цветов по темам (hex)

    Фоны (Primitive / Contrast / MoreContrast):
    - default: `#000000` / `#0000ff` / `#008000` (tview-дефолт Contrast=navy, MoreContrast=зелёный!)
    - dark: `#000000` / `#000000` / `#606060`
    - light: `#ffffff` / `#ffffff` / `#d3d3d3`
    - catppuccin-latte: `#eff1f5` / `#ccd0da` / `#e6e9ef` (Base / Surface0 / Mantle — MoreContrast переопределён на Mantle в theme.go:203)
    - catppuccin-frappe: `#303446` / `#414559` / `#51576d`
    - catppuccin-macchiato: `#24273a` / `#363a4f` / `#494d64`
    - catppuccin-mocha: `#1e1e2e` / `#313244` / `#45475a`

    Семантические цвета (Primary / Secondary / Graphics / Tertiary / Inverse / Accent / Muted / Highlight / Error):
    - default: `#ffffff` / `#ffff00` / `#ffffff` / `#008000` / `#0000ff` / `#00ffff` / `#808080` / `#ffff00` / `#ff0000`
    - dark: `#ffffff` / `#808080` / `#ffffff` / `#008000` / `#0000ff` / `#ffff00` / `#808080` / `#ffff00` / `#ff0000`
    - light: `#000000` / `#696969` / `#008b8b` / `#008000` / `#ffffff` / `#800080` / `#696969` / `#008080` / `#8b0000`
    - latte: `#4c4f69` / `#4c4f69` / `#1e66f5` / `#8c8fa1` / `#eff1f5` / `#1e66f5` / `#5c5f77` / `#b00020` / `#d20f39`
    - frappe: `#c6d0f5` / `#e5c890` / `#99d1db` / `#838ba7` / `#303446` / `#99d1db` / `#a5adce` / `#e5c890` / `#e78284`
    - macchiato: `#cad3f5` / `#eed49f` / `#91d7e3` / `#8087a2` / `#24273a` / `#91d7e3` / `#a5adcb` / `#eed49f` / `#ed8796`
    - mocha: `#cdd6f4` / `#f9e2af` / `#89dceb` / `#7f849c` / `#1e1e2e` / `#89dceb` / `#a6adc8` / `#f9e2af` / `#f38ba8`

    Порядок колонок в таблице матрицы ниже: default, dark, light, latte, frappe, macchiato, mocha (latte/frappe/macchiato/mocha = catppuccin-*). FAIL = ratio < 4.5.

    ## 2. Пары, УЖЕ покрытые TestBuiltinControlContrast (контекст, не дублируются в новой матрице)

    В `theme_test.go:95-109` 15 строк, но уникальных значений пар 11 (WCAG ratio симметричен, поэтому порядок fg/bg на ratio не влияет):
    1. `Muted` on `PrimitiveBg` (`label`, `field/separator` — дубль): реально рисуется подписями несфокусированных пунктов focusedForm (`focused_form.go:59-69`), индикатором DropDown `▼` вне фокуса, `hint` usage-строками, приоритетом в невыбранной строке дерева, неактивными вкладками logic, `Muted` в markdown (Strikethrough/BlockQuote/HorizontalRule) и в Details.
    2. `PrimaryTextColor` on `ContrastBg` (`field/display`, `checkbox`): текст InputField/TextArea/DropDown в формах, невыбранная standalone-кнопка `NewButton` (`button.go:44`), текст Modal (`modal.go:35-49`), CodeBlock в markdown, summary-редактор run.
    3. `PrimaryTextColor` on `MoreContrastBg` (`field/focus`, `field/editing`, `tree/selected` — одинаковая пара): реально только фон сфокусированного закрытого DropDown и невыбранные опции открытого DropDown (`dropdown.go:71-79`) + выбранная строка дерева (основной текст). ВАЖНО: текст сфокусированных InputField/TextArea в формах лежит на `ContrastBg`, а не на `MoreContrastBg` (focusedForm перезадаёт их bg каждый кадр).
    4. `Highlight` on `ContrastBg` (`focus/marker`): боковые маркеры `┃` (`focused_form.go:167` рисует их с bg `ContrastBackgroundColor`) и активный tab в `logic_tabs.go`.
    5. `SecondaryTextColor` on `ContrastBg` (`selector`): в оформленных `styleForm` формах фактически НЕ рисуется как label (labels перезаписаны Muted/Highlight на PrimitiveBg) — только tview default до styleForm; `SecondaryTextColor` реально на `PrimitiveBg` (см. N4).
    6. `ContrastSecondaryTextColor` on `ContrastBg` (`selector/options`): открытые опции DropDown перекрашиваются в PrimaryText/MoreContrast и PrimitiveBg/Highlight; InputField placeholder в приложении не задан ни разу — текстовых глифов этой пары в обычном UI нет (есть только disabled standalone Button bg Contrast).
    7. `ButtonText` on `ButtonBackground` (`button/unselected`), 8. `ButtonDisabledText` on `ButtonBackground` (`button/disabled`), 9. `PrimitiveBg` on `Highlight` (`button/activated`): кнопки Form/Modal после styleForm и выбранная опция/маркер `>` открытого DropDown (`dropdown.go:68-70,102-119`).
    10. `Highlight` on `PrimitiveBg` (`status`): статусная строка/hints (`status.go`, `presentation.go:178`), focused label формы (тот же fg/bg hex), заголовки таблиц (SetSelectable(false) — не инвертируются), `Highlight` в Details/дереве? (StateColor blocked = Highlight на PrimitiveBg — тоже эта пара), lisp String token вне выделения, markdown Strong/LinkText, критерии hint Highlight.
    11. `Error` on `PrimitiveBg` (`error`): ошибки статусной строки, State deleted/Kind bug в невыбранных строках дерева и Details, lisp Error вне выделения, hint ошибки форм.

    ## 3. НОВЫЕ фактические пары (не покрытые TestBuiltinControlContrast) — замер по 7 темам

    | ID | Семантическая пара (fg on bg) | Где фактически рисуется | default | dark | light | latte | frappe | macchiato | mocha | FAIL тем |
    |---|---|---|---|---|---|---|---|---|---|---|
    | N1 | PrimaryText on PrimitiveBg | Обычный текст TextView (Help, Details, UX baseline/replay/report, diff panes, logic ref Details), невыбранный текст List и Table, невыбранная кнопка Modal без style override, markdown Text/Document, usage reference TextView, plain текст logic editor/viewer, кнопки standalone NewButton? (нет — те на ContrastBg) | 21.00 OK | 21.00 OK | 21.00 OK | 7.06 OK | 8.06 OK | 9.92 OK | 11.34 OK | 0 |
    | N2 | PrimitiveBg on PrimaryText | Выбранный пункт всех List (кроме Cases main) — list.go:109; выбранные ячейки Table (инверсия tview без SetSelectedStyle — table.go:1349, затирает и inline-теги, поэтому selected cell цвета Kind/State/Muted становятся PrimitiveBg на PrimaryText!); focused Checkbox `focusStyle` (`PrimaryText`→bg, `ContrastBg`→fg — проверить ниже в примечании); невыделенный текст с выделением в TextArea; focused кнопка Modal без SetButtonStyle | 21.00 OK | 21.00 OK | 21.00 OK | 7.06 OK | 8.06 OK | 9.92 OK | 11.34 OK | 0 |
    | N3 | PrimaryText on PrimaryText | Default-токены lisp (`Text`, `NameOther` — обычные имена переменных/символов) внутри активного выделения TextArea редактора logic (`lisp_highlight.go:64,89` ставит fg=PrimaryText на bg выделения PrimaryText). Подтверждено ячейкой SimulationScreen: fg=#ffffff bg=#ffffff | 1.00 FAIL | 1.00 FAIL | 1.00 FAIL | 1.00 FAIL | 1.00 FAIL | 1.00 FAIL | 1.00 FAIL | 7 |
    | N4 | SecondaryText on PrimitiveBg | StateColor(`open`) и KindColor(`subtask`) в дереве/Details/search; labels ВСЕХ standalone InputField (Query поиска, Search зависимостей, Prompt агента, note запуска, Filter UX-экранов, Input logic reference/search/quick-open) — labelStyle tview; markdown `Emph`; disabled DropDown | 19.56 OK | 5.32 OK | 5.49 OK | 7.06 OK | 7.62 OK | 10.20 OK | 12.91 OK | 0 |
    | N5 | Accent on PrimitiveBg | StateColor(`ready`), KindColor(`epic`) в дереве/Details/search; заголовки в Details/group, Header bar (`presentation.go:177`), логические diff added-строки, regression status pass в viewer/table; markdown Heading/Link; lisp Keyword/Builtin вне выделения | 16.75 OK | 19.56 OK | 9.42 OK | 4.34 FAIL | 7.33 OK | 9.14 OK | 10.54 OK | 1 |
    | N6 | GraphicsColor on PrimitiveBg | KindColor(`story`) маркер в дереве; lisp Operator и Punctuation вне выделения (скобки, стрелки — в коде lisp встречаются сплошь) | 21.00 OK | 21.00 OK | 4.15 FAIL | 4.34 FAIL | 7.33 OK | 9.14 OK | 10.54 OK | 2 |
    | N7 | TertiaryText on PrimitiveBg | Вторичная строка List (`list.go:107` secondaryTextStyle — рисуется И на невыбранных, И на выбранных строках, подтверждено ячейкой на selected строке): ID зависимостей/документов/trash, group+path в UX, отчёты compare/baseline-save, signature в logic reference, persona.Description / scenario.Goal в smoke-pick, ID кейса в `RegressionPlanForm.Cases`; плюс placeholder standalone `PersonaForm.goalInput` (`textarea.go:356`, единственный SetPlaceholder в приложении) | 4.09 FAIL | 4.09 FAIL | 5.14 OK | 2.83 FAIL | 3.65 FAIL | 4.14 FAIL | 4.44 FAIL | 6 |
    | N8 | InverseText on PrimaryText | Фокусная (activated) standalone `tview.NewButton` БЕЗ переопределения activatedStyle: кнопочный ряд `newButtonRow` в fixture/criteria формах (`resource_form.go:90`, `fixture_form.go:119`, `criteria_form.go:134`) и кнопки целей persona (`persona_form.go:151`). `button.go:45`: activatedStyle = fg InverseText на bg PrimaryText. Подтверждено SimulationScreen: fg=#0000ff bg=#ffffff | 8.59 OK | 8.59 OK | 21.00 OK | 7.06 OK | 8.06 OK | 9.92 OK | 11.34 OK | 0 |
    | N9 | Accent on MoreContrastBg | Выбранная строка дерева: Kind=epic маркер (`semanticText` тег сохраняет fg Accent, `tree.go:130-135` принудительно ставит bg `treeSelectedStyle` = MoreContrastBg) | 4.10 FAIL | 5.86 OK | 6.29 OK | 4.04 FAIL | 4.26 FAIL | 5.15 OK | 5.86 OK | 3 |
    | N10 | GraphicsColor on MoreContrastBg | Выбранная строка дерева: Kind=story маркер (fg GraphicsColor на MoreContrastBg) | 5.14 OK | 6.29 OK | 2.77 FAIL | 4.04 FAIL | 4.26 FAIL | 5.15 OK | 5.86 OK | 3 |
    | N11 | SecondaryText on MoreContrastBg | Выбранная строка дерева: State=open или Kind=subtask маркер (fg SecondaryText на MoreContrastBg) | 4.78 OK | 1.59 FAIL | 3.67 FAIL | 6.57 OK | 4.43 FAIL | 5.75 OK | 7.18 OK | 3 |
    | N12 | Muted on MoreContrastBg | Выбранная строка дерева: колонка приоритета `pN` (`app.go:510`) и Muted-части выбранного group-узла (`groups.go:103-108`) | 1.30 FAIL | 1.59 FAIL | 3.67 FAIL | 5.14 OK | 3.23 FAIL | 3.73 FAIL | 4.10 FAIL | 6 |
    | N13 | Highlight on MoreContrastBg | Выбранная строка дерева: State=blocked маркер (fg Highlight на MoreContrastBg) | 4.78 OK | 5.86 OK | 3.19 FAIL | 6.02 OK | 4.43 FAIL | 5.75 OK | 7.18 OK | 2 |
    | N14 | Error on MoreContrastBg | Выбранная строка дерева: Kind=bug или State=deleted маркер (fg Error на MoreContrastBg) | 1.28 FAIL | 1.57 FAIL | 6.69 OK | 4.46 FAIL | 2.70 FAIL | 3.36 FAIL | 3.94 FAIL | 6 |
    | N15 | Highlight on PrimaryText | (а) Выбранный кейс в `RegressionPlanForm.Cases`: `SetSelectedTextColor(Highlight)` меняет только fg default selectedStyle, bg остаётся PrimaryTextColor (`regression_plan_form.go:57-59`, `presentation.go:204`). Подтверждено SimulationScreen: fg=#ffff00 bg=#ffffff. (б) lisp `LiteralString` токен внутри выделения TextArea редактора | 1.07 FAIL | 1.07 FAIL | 4.40 FAIL | 1.09 FAIL | 1.06 FAIL | 1.03 FAIL | 1.14 FAIL | 7 |
    | N16 | Accent on PrimaryText | lisp Keyword и NameBuiltin/Function токены внутри выделения TextArea редактора logic. Подтверждено SimulationScreen: fg=#00ffff bg=#ffffff | 1.25 FAIL | 1.07 FAIL | 2.23 FAIL | 1.63 FAIL | 1.10 FAIL | 1.09 FAIL | 1.08 FAIL | 7 |
    | N17 | SecondaryText on PrimaryText | lisp LiteralNumber токены внутри выделения TextArea редактора | 1.07 FAIL | 3.95 FAIL | 3.83 FAIL | 1.00 FAIL | 1.06 FAIL | 1.03 FAIL | 1.14 FAIL | 7 |
    | N18 | GraphicsColor on PrimaryText | lisp Operator/Punctuation токены внутри выделения TextArea редактора | 1.00 FAIL | 1.00 FAIL | 5.07 OK | 1.63 FAIL | 1.10 FAIL | 1.09 FAIL | 1.08 FAIL | 6 |
    | N19 | Muted on PrimaryText | lisp Comment токены внутри выделения TextArea редактора | 3.95 FAIL | 3.95 FAIL | 3.83 FAIL | 1.28 FAIL | 1.45 FAIL | 1.50 FAIL | 1.54 FAIL | 7 |
    | N20 | Error on PrimaryText | lisp Error токены внутри выделения TextArea редактора | 4.00 FAIL | 4.00 FAIL | 2.10 FAIL | 1.47 FAIL | 1.73 FAIL | 1.66 FAIL | 1.60 FAIL | 7 |

    Примечания к точности пар:
    - В N2 упоминание focused Checkbox: по коду `Checkbox.SetFieldBackgroundColor/SetFieldTextColor` (`checkbox.go:120-133`) строит `focusStyle` = bg=fieldTextColor (PrimaryText) и fg=fieldBgColor (ContrastBg), то есть фактическая пара focused checkbox = **`ContrastBg` on `PrimaryText`** (WCAG ratio симметричен и равен N2 = 21.00/7.06/… — отдельной строкой не дублировал, но для guard-теста корректно писать пару по фактическим цветам или использовать ratio).
    - Аналогично инверсия выбранных Table-ячеек даёт пару `PrimitiveBg` фоном и цвет ячейки (KindColor/StateColor/Muted) текстом — ratio симметричен и совпадает с N5/N4/N5-latte и т.д., т.е. новых уникальных ratio сверх строк N1–N20 не создаёт.

    ## 4. Главные выводы и уточнения к исходной гипотезе задачи

    1. **`InverseTextColor`**: исходная гипотеза про пару `InverseText on ContrastBackground` НЕ подтвердилась — tview использует `InverseTextColor` только в одном месте (`button.go:45`, `activatedStyle` NewButton), а там фоном служит `PrimaryTextColor`, не `ContrastBackgroundColor`. Реальная пара **N8 `InverseText on PrimaryText` проходит порог 4.5 во всех 7 темах (7.06–21.00)**. Менять `InverseTextColor` ради встроенных тем не нужно (только учитывать её при валидации кастомных тем по паре с PrimaryText).
    2. **`TertiaryTextColor`**: подтверждён как реальный текст на `PrimitiveBg` в списках с secondary text (ID, подписи, пути, сигнатуры — широко распространено) и placeholder `goalInput` — N7 проваливается в 6 из 7 тем (проходит только light 5.14). Для кастомных тем при отсутствии `tertiary-text` наследуется `ColorGreen` от Default (`load.go:80,96`).
    3. **Новый самый массовый дефект — фон `PrimaryTextColor` при выделении/инверсии**: почти все токены lisp-подсветки внутри выделения редактора logic и выбранный кейс в `Cases` (N15–N20, N3) имеют контраст 1.00–4.40 во всех/почти всех темах (обычные идентификаторы в выделении невидимы: 1.00 во всех 7 темах). Это НЕ цветовые значения палитры сами по себе, а механизм отрисовки: `highlightLisp` безусловно перекрашивает fg выделенных ячеек в токенный цвет поверх bg выделения PrimaryText, а `Cases` меняет только fg selectedStyle без смены bg. Шагу 1/2 нужно решить: исправлять ли выбор цвета в TUI (например, для выделенного текста lisp рисовать на контрастном selection bg или не перекрашивать выделенные ячейки в слабые токенные fg) или настраивать selected-стиль — иначе изменением одних констант палитры N3/N15–N20 до 4.5 не поднять (для N3 fg=bg=PrimaryText неразрешим числом палитры).
    4. **Выбранная строка дерева (`MoreContrastBg`)**: 6 пар с цветными маркерами/приоритетом (`N9–N14`) проваливаются в 2–6 темах каждая. Важна особенность `default` темы: её `MoreContrastBg` — чистый зелёный `#008000` и `ContrastBg` — синий `#0000ff` (tview-дефолт), отсюда низкие контрасты цветных маркеров на выбранной строке дерева. `TestBuiltinControlContrast` проверял на `MoreContrastBg` только `PrimaryTextColor` и не видел цветных маркеров fixed-колонок (`tree.go:130-135` сохраняет tag-fg и меняет только bg).
    5. **Невыбранные State/Kind/семантические цвета на PrimitiveBg**: проблемы только в `Accent` на latte (4.34, как в исходном анализе) и `GraphicsColor` на light (4.15) и latte (4.34, где Story kind = Blue `#1e66f5`). `SecondaryText` на PrimitiveBg проходит везде (5.32–19.56).
    6. **Прочие точные находки по местам рисования**:
       - `Error`-подсветка label поля при ошибке валидации (`markTitleError` в plan form, `colorizeLabel(..., Error)` в case form) ЗАТИРАЕТСЯ следующим `focusedForm.Draw` (`focused_form.go:59-69` безусловно ставит labelColor Muted или Highlight). Error в тексте полей/статуса остаётся, но label не красится Error — отдельное наблюдение для будущей задачи (не блокирует палитру).
       - Выделение внутри обычного TextArea/InputField вне lisp-подсветки (`PrimitiveBg` fg на `PrimaryText` bg = N2) контрастное; проблема именно в перекраске токенов внутри выделения.
       - Стили виджетов tview (`List`, `TextArea`, `NewButton`, `NewTableCell` и т.п.) фиксируют `tview.Styles` при создании; `ApplyPreferences` (`presentation.go:167-217`) при смене темы перекрашивает не все уже созданные списки/поля (например, `Cases` и основные формы перекрашиваются, остальные списки — только при пересоздании). Включать ли это в объём шага 2 — решить в шаге 1, соблюдая ограничение минимальности.
       - Markdown CodeBlock (`markdown_cache.go:134-136`) рисует фиксированную палитру chroma (`monokai` для тёмного фона, `pygments` для светлого; выбор по яркости `PrimitiveBackgroundColor`) поверх фона `ContrastBackgroundColor` — это сторонние hex цвета chroma, а не семантические цвета Theme. Для step 1 отчёта отметить как отдельную группу (или обосновать исключение/проверить `backgroundIsLight` против ContrastBg).
       - Disabled standalone `InputField` `note` при удалённом плане (`regression_run.go:307`) и UX-disable полей: tview использует `field.backgroundColor`, который у standalone InputField остаётся `tcell.ColorDefault` (цвет терминала, hex=0 в tcell), поэтому численно через hex не фиксируется — зависит от дефолтного фона терминала.

    Для шага 1: при перечислении пар в расширенном guard-тесте дедуплицировать по фактическим hex парам на каждую тему, а для N3 и N15–N20 сначала зафиксировать способ устранения на уровне TUI-рисования/стиля выделения, так как константы палитры их физически не исправляют (N3 требует fg≠bg).
created_at: 2026-12-30T11:50:04.897945883Z
updated_at: 2026-12-30T11:59:42.454163591Z
completed_at: 2026-12-30T11:59:42.454163591Z
reopened_at: null
deleted_at: null
---

Построить фактическую матрицу пар «текст-на-фоне» в реальных виджетах TUI по описанию родительской задачи (дерево State/Kind и Muted, подписи/подсказки форм, статусная строка, lisp-подсветка, экраны regressions/UX, selected-состояния, фактические места рисования InverseText / TertiaryTextColor и пользовательских тем). Пары, уже покрытые TestBuiltinControlContrast, не дублировать, но перечислить как контекст. Замерить WCAG 2.1 контраст для всех 7 встроенных тем (порог 4.5:1) воспроизводимым способом (go test/script по tcell цветам), зафиксировать полную таблицу результатов в result подзадачи. Код поведения не менять.

<!-- tasking-decompose:fingerprint=e7a9b6b2ddbf0df7645f00e6e70b90d638fb80284e52358d05468ea02c2588ca:index=0 -->
