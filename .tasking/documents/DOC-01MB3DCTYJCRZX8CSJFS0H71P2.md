---
schema: 1
id: DOC-01MB3DCTYJCRZX8CSJFS0H71P2
title: 'Отчёт контраста тем оформления: матрица, предложенные значения и решения'
entity_id: TSK-01MAXWHYK20ANBQYV72D6H8TVZ
created_at: 2026-12-30T12:04:30.802731649Z
updated_at: 2026-12-30T12:04:30.802731649Z
deleted_at: null
---

# Отчёт контраста тем оформления

Задача: `TSK-01MAXWHYK20ANBQYV72D6H8TVZ` (порог WCAG 2.1 — **4.5:1**).
Входные данные: фактическая матрица и замеры шага 0 (`SUB-01MB3CJDB1NKZ7B04TK3KKFPRV`, коммит завершения `60b3d6b`). Все предложенные ниже значения и решения проверены численно временным Go-прогоном по `contrastRatio` (`theme_test.go:237-255`) на структурах `Theme` с симуляцией изменений — все 16 целевых пар проходят >= 4.5 во всех 7 встроенных темах. Временные probe-файлы удалены.

## 1. Итоговые решения (кратко)

1. **Палитра (`internal/theme/theme.go`)** меняется только в 5 точках: `TertiaryTextColor` (default/dark → `ColorGray`, light явно остаётся `ColorGreen`, latte → `Subtext1`, frappe/macchiato/mocha → `Overlay2`), `Accent` latte (`Blue` → `Mauve`), `GraphicsColor` latte (`Blue` → `Mauve`) и `GraphicsColor` light (`ColorDarkCyan` → `ColorTeal`). `InverseTextColor` и `Button*` не меняются.
2. **Выбор цвета в TUI (`internal/tui`)** — три минимальные правки там, где константами палитры проблему не решить:
   - выбранная строка дерева: fixed-колонки И основная подпись с inline-тегами приводятся к `selectedTextStyle` целиком (fg и bg), а не только к bg (`tree.go:130-135`);
   - выбранный кейс в `RegressionPlanForm.Cases`: `SetSelectedTextColor` меняется с `Highlight` на `PrimitiveBackgroundColor` (стандартное выделение List `PrimitiveBg on PrimaryText`), в `regression_plan_form.go:58` и `presentation.go:205`;
   - подсветка lisp в активном выделении TextArea (`lisp_highlight.go:63-65`): ячейки с фоном выделения (bg != `PrimitiveBackgroundColor` текстового стиля; при штатном `selectedStyle` это bg == `PrimaryTextColor`) **не перекрашиваются** в цвета токенов — сохраняется контрастная пара выделения `PrimitiveBg on PrimaryText` (7.06–21.00 во всех темах). Вне выделения подсветка токенов полностью сохраняется.
3. **Пользовательские темы** с провалом контраста **отклоняются при загрузке ошибкой** (`loadFile`/`LoadCustom`), а не принимаются молча и не дают только тихий warning. Ошибка перечисляет все проваленные пары темы с именем темы, именем пары, fg/bg hex и ratio. На старте приложения уже существующий путь `app.go:167-170,215-216` падает не в панику: берёт `theme.Builtins()`, применяет `Default()` и показывает `themeErr` через `app.setError(themeErr)` в статусной строке.
4. **Исключения/границы матрицы**: сторонняя chroma-палитра Markdown CodeBlock вынесена в отдельную задачу `TSK-01MB3DB2MMGMFF3MG7J1CSBEK7` (числа ниже); перезапись Error-label фокусной формой — отдельный баг `BUG-01MB3DB33C4KEH5KZ387SZVBZQ`; disabled `InputField` на `tcell.ColorDefault` фоне терминала и логические не-рисуемые строки (`selector`, `selector/options`) пояснены ниже.

## 2. Таблица «тема × пара × контраст (до) × где встречается × решение»

Колонки ratio: default / dark / light / latte / frappe / macchiato / mocha (порог 4.5:1). Полные пред-замеры всех 20 пар — в `result` подзадачи `SUB-01MB3CJDB1NKZ7B04TK3KKFPRV`.

| Пара / темы с провалом | Ratio до (провалы выделены по значениям) | Где встречается | Предложенное значение / исправление | Ratio после |
|---|---|---|---|---|
| **N7 `TertiaryTextColor` on `PrimitiveBg`** — провал 6/7: default **4.09**, dark **4.09**, latte **2.83**, frappe **3.65**, macchiato **4.14**, mocha **4.44** (light 5.14 OK) | Списки с secondary text (`list.go:107`, также на выбранных строках списка): ID в dependencies/documents/trash, group+path в UX, отчёты, сигнатуры logic reference, описания smoke-pick, ID кейса в `Cases`; placeholder `PersonaForm.goalInput` | default: `t.Styles.TertiaryTextColor = tcell.ColorGray` в `Default()`; dark наследует от Default; light: явно закрепить `light.Styles.TertiaryTextColor = tcell.ColorGreen` (текущий эффективный #008000). latte: `flavor.Subtext1()` (`#5c5f77`). frappe/macchiato/mocha: `flavor.Overlay2()` в общем Catppuccin-литерале (`theme.go:192`) — `#949cbb`, `#939ab7`, `#9399b2` | default 5.32, dark 5.32, light 5.14, latte 5.53, frappe 4.53, macchiato 5.29, mocha 5.81 (min 4.53) |
| **N5 `Accent` on `PrimitiveBg`** — latte **4.34** (остальные 7.06–19.56 OK) | State ready, Kind epic, Details/Header titles, diff added, status pass, markdown Heading/Link, lisp keyword вне выделения | latte: `Accent = flavor.Mauve()` (`#8839ef`) вместо `Blue` в ветке `if flavor == catppuccin.Latte` (`theme.go:200`) | latte 4.79 (min по темам 4.79) |
| **N6 `GraphicsColor` on `PrimitiveBg`** — light **4.15**, latte **4.34** (остальные OK) | Kind story маркер в дереве; lisp Operator/Punctuation вне выделения (скобки) | light: `Styles.GraphicsColor = tcell.ColorTeal` (`#008080`, theme.go:120 вместо DarkCyan). latte: `Styles.GraphicsColor = flavor.Mauve()` (`#8839ef`, тот же `Mauve`, что Accent latte) | light 4.77, latte 4.79 (min 4.77) |
| **N4 `SecondaryText` on `PrimitiveBg`** — 0 провалов (5.32–19.56) | State open, Kind subtask, labels standalone InputField, markdown Emph, disabled DropDown | без изменений — включить в guard/валидационный набор | min 5.32 |
| **N1 `PrimaryText` on `PrimitiveBg`** — 0 провалов (7.06–21.00) | Обычный текст TextView/List/Table/modal, markdown Text, usage reference, plain текст logic | без изменений в палитре — включить в guard/валидационный набор | min 7.06 |
| **N8 `InverseText` on `PrimaryText`** — 0 провалов (7.06–21.00) | ЕДИНСТВЕННОЕ реальное место InverseText: focused standalone `NewButton` (`button.go:45`) в `newButtonRow` (fixture/criteria) и кнопках целей persona | `InverseTextColor` НЕ менять; включить реальную пару в guard/валидационный набор | min 7.06 |
| **N9 `Accent` / N10 `Graphics` / N11 `Secondary` / N12 `Muted` / N13 `Highlight` / N14 `Error` on `MoreContrastBg`** — провалы в 2–6 темах на пару (напр. Muted 1.30 default, Error 1.28 default, Accent 4.10 default/4.04 latte/4.26 frappe) | Выбранная строка дерева: fg из inline `semanticText` тегов маркеров Kind/State/приоритета и подписи group, bg принудительно `MoreContrastBg` (`tree.go:130-135`). Палитрой не решить для всех сразу (у default `MoreContrastBg` = зелёный `#008000`) | TUI-решение в `tree.go:133-135`: для `node == t.GetCurrentNode()` брать из `node.GetSelectedTextStyle().Decompose()` ОБА цвета: `style.Foreground(fg).Background(bg)`. Цикл уже идёт от inner `x` до `right`, поэтому накрывает и fixed-колонки, и inline-теги основной подписи группы. После правки на выбранной строке дерева рисуется только пара `PrimaryText on MoreContrastBg` | `PrimaryText on MoreContrastBg` (уже `tree/selected`): default 5.14, dark 6.29, light 14.03, latte 6.57, frappe 4.68, macchiato 5.59, mocha 6.31 (min 4.68) |
| **N15a `Highlight` on `PrimaryText`** — провал 7/7 (1.07 / 1.07 / 4.40 / 1.09 / 1.06 / 1.03 / 1.14) | Выбранный кейс `RegressionPlanForm.Cases`: задан только selected fg = Highlight, bg остался default `PrimaryTextColor` | TUI-решение: `form.Cases.SetSelectedTextColor(selected.Styles.PrimitiveBackgroundColor)` в `regression_plan_form.go:58` и `form.Cases...SetSelectedTextColor(selected.Styles.PrimitiveBackgroundColor)` в `presentation.go:205` — то же выделение, что у остальных List | `PrimitiveBg on PrimaryText` (N2): min 7.06 (7.06–21.00) |
| **N3 `PrimaryText on PrimaryText`** — 1.00 во всех 7 темах; **N15b, N16–N20 токены lisp on `PrimaryText`** — провалы 6–7/7 (1.00–5.07) | Выделенный фрагмент в редакторе logic: `highlightLisp` ставит fg токена поверх bg выделения `PrimaryTextColor` (`lisp_highlight.go:63-65`). N3 неразрешима никакой палитрой (fg == bg) | TUI-решение в `logicEditorField.highlightLisp`: получать из `screen.GetContent` стиль ячейки, делать `_, bg, _ := style.Decompose()`; перекрашивать `style.Foreground(lispTokenColor(...))` только если `bg == f.editor.app.ColorTheme.Styles.PrimitiveBackgroundColor` (нормальный фон TextArea), иначе оставить ячейку выделения со штатным fg/bg. Проверено: `SetSelectedStyle` в проде не вызывается, `selectedStyle` tview = bg `PrimaryText` / fg `PrimitiveBg`. После правки lisp-токены рисуются только на `PrimitiveBg` (N5/N6 исправлены выше, Highlight/Muted/Error на PrimitiveBg уже проходят), а выделенные ячейки — `PrimitiveBg on PrimaryText` | выделение `PrimitiveBg on PrimaryText` min 7.06; lisp-токены на PrimitiveBg все >= 4.53 (сводный min) |
| **N2 `PrimitiveBg` on `PrimaryText`** (и `ContrastBg on PrimaryText` focused Checkbox — ratio симметричен `field/display`) — 0 провалов (7.06–21.00) | Выбранный List item, инвертированные selected ячейки Table (tview инверсия сбрасывает inline-теги к этой паре), plain TextArea selection, кнопки Modal без style override; focused Checkbox (`ContrastBg` fg on `PrimaryText` bg) | без изменений — `selection/row` добавить в guard/валидацию; пара Checkbox focused совпадает по ratio с `field/display` | min 7.06 |

### Почему выбраны именно эти значения палитры

- **Frappe `Overlay2` (`#949cbb`, 4.53)** — первый шаг от `Overlay1` (`#838ba7`, 3.65) в сторону `Subtext` в шкале Catppuccin; в `Subtext0` цвет ушёл бы к `Muted` (`#a5adce`), а здесь `Tertiary` остаётся заметно темнее `Muted` (4.53 против 5.55 на Base) — сохранена градация иерархии. Macchiato `Overlay2` 5.29 (Muted 6.62), Mocha `Overlay2` 5.81 (Muted 7.37) — та же градация.
- **Latte `Subtext1` (`#5c5f77`, 5.53)** — в Latte `Overlay2` даёт только 3.49, а `Subtext0` 4.37 (< 4.5); единственный значение семейства Subtext/Overlay проходящее 4.5 — `Subtext1`. В Latte `Muted` уже равен `Subtext1`, поэтому на одной latte Tertiary и Muted совпадут по цвету (сознательный минимальный компромисс по ограничению «из той же палитры»; контраст важнее искусственного оттенка вне палитры). На остальных темах Tertiary остаётся светлее Muted/Secondary и отличается от них.
- **Default/dark `tcell.ColorGray` (`#808080`, 5.32 на `#000000`)** — стандартный именованный цвет базовой палитры tview; прежний `ColorGreen` (`#008000`, 4.09) был tview-дефолтом, случайно попавшим из `tview.Styles` без переопределения. `ColorOlive` (#808000, 5.01) отклонён как давший жёлто-оливковый оттенок вторичному тексту. В Default/dark Tertiary совпадает с Muted (Gray) — допустимо, иерархия полей держится фонами.
- **Latte `Mauve` (`#8839ef`) для `Accent` и `GraphicsColor`** — холодный сине-фиолетовый оттенок из официальной палитры Latte (ближайший по характеру к blue-violet, сохраняет «цветной» акцент, в отличие от нейтральных Subtext/Text). На Base даёт 4.79. `Lavender` (2.81), `Blue` (4.34), `Sapphire`/`Sky`/`Teal` (2.47–3.31) не проходят 4.5. `Mauve` на `MoreContrastBg` даёт 4.45 — именно поэтому одновременно вводится правка выбранной строки дерева (после неё `Accent` на `MoreContrastBg` больше не рисуется).
- **Light `tcell.ColorTeal` (`#008080`, 4.77)** — минимальная коррекция от `ColorDarkCyan` (`#008b8b`, 4.15) в той же бирюзовой гамме стандартной палитры tcell.

## 3. Единый список пар для guard-теста и валидации пользовательских тем

Предлагается ввести в `internal/theme` (например, `contrast.go` или в `theme.go`) одну неэкспортируемую функцию:
`textContrastPairs(t Theme) []textContrastPair` (структура `{name string; fg, bg tcell.Color}`), возвращающую **16 фактических пар ниже**. Внутри загрузки/теста дедуплицировать по неупорядоченной паре hex `(min(hex(fg),hex(bg)), max(...))` на каждую тему — чтобы одинаковые по hex пары не выводились в ошибке дважды.

| Имя пары в общем списке | Foreground | Background | Уже есть в TestBuiltinControlContrast? | Min ratio по 7 темам после правок (значения по порядку default/dark/light/latte/frappe/macchiato/mocha) |
|---|---|---|---|---|
| `label` | `t.Muted` | `t.Styles.PrimitiveBackgroundColor` | да (`label`) | min 5.32 — [5.32, 5.32, 5.49, 5.53, 5.55, 6.62, 7.37] |
| `text/plain` | `PrimaryTextColor` | `PrimitiveBackgroundColor` | **новая** | min 7.06 — [21.00, 21.00, 21.00, 7.06, 8.06, 9.92, 11.34] |
| `text/secondary` | `SecondaryTextColor` | `PrimitiveBackgroundColor` | **новая** | min 5.32 — [19.56, 5.32, 5.49, 7.06, 8.06, 10.20, 12.91] |
| `accent/data` | `t.Accent` | `PrimitiveBackgroundColor` | **новая** | min 4.79 — [16.75, 19.56, 9.42, 4.79, 7.33, 9.14, 10.54] |
| `graphics/kind` | `Styles.GraphicsColor` | `PrimitiveBackgroundColor` | **новая** | min 4.77 — [21.00, 21.00, 4.77, 4.79, 7.33, 9.14, 10.54] |
| `tertiary/text` | `Styles.TertiaryTextColor` | `PrimitiveBackgroundColor` | **новая** | min 4.53 — [5.32, 5.32, 5.14, 5.53, 4.53, 5.29, 5.81] |
| `field/display` | `PrimaryTextColor` | `ContrastBackgroundColor` | да (`field/display`, `checkbox`) | min 5.17 — [8.59, 21.00, 21.00, 5.17, 6.19, 7.55, 8.69] |
| `dropdown/options` | `PrimaryTextColor` | `MoreContrastBackgroundColor` | по hex да (`field/focus`, `tree/selected`) — имя отдельное | min 4.68 — [5.14, 6.29, 14.03, 6.57, 4.68, 5.59, 6.31] |
| `selection/row` | `PrimitiveBackgroundColor` | `PrimaryTextColor` | **новая** | min 7.06 — [21.00, 21.00, 21.00, 7.06, 8.06, 9.92, 11.34] |
| `button/activated` | `PrimitiveBackgroundColor` | `t.Highlight` | да (`button/activated`) | min 4.77 — [19.56, 19.56, 4.77, 6.48, 7.62, 10.20, 12.91] |
| `status` | `t.Highlight` | `PrimitiveBackgroundColor` | да (`status`) | min 4.77 — [19.56, 19.56, 4.77, 6.48, 7.62, 10.20, 12.91] |
| `error` | `t.Error` | `PrimitiveBackgroundColor` | да (`error`) | min 4.65 — [5.25, 5.25, 10.01, 4.80, 4.65, 5.96, 7.08] |
| `button/unselected` | `t.ButtonText` | `t.ButtonBackground` | да (`button/unselected`) | min 5.86 — [19.56, 5.86, 18.43, 6.48, 7.62, 10.20, 12.91] |
| `button/disabled` | `t.ButtonDisabledText` | `t.ButtonBackground` | да (`button/disabled`) | min 4.82 — [5.32, 6.29, 4.82, 5.53, 5.55, 6.62, 7.37] |
| `button/standalone-focus` | `Styles.InverseTextColor` | `Styles.PrimaryTextColor` | **новая** | min 7.06 — [8.59, 8.59, 21.00, 7.06, 8.06, 9.92, 11.34] |
| `focus/marker` | `t.Highlight` | `ContrastBackgroundColor` | да (`focus/marker`; также inline `Code` markdown Highlight on ContrastBg) | min 4.74 — [8.00, 19.56, 4.77, 4.74, 5.85, 7.76, 9.89] |

Как применять в шаге 2 (`TestBuiltinControlContrast`):
- **Не удалять и не ослаблять** существующие 15 строк и две не-ratio проверки (`ButtonBackground != ContrastBg`, `ButtonText != ButtonDisabledText`).
- В `TestBuiltinControlContrast` добавить к существующему slice только **7 genuinely-new строк** (`text/plain`, `text/secondary`, `accent/data`, `graphics/kind`, `tertiary/text`, `selection/row`, `button/standalone-focus`) из общего списка по именам — без дублирования уже проверяемых пар (по требованию родителя «не дублировать, расширять тот же тест»). `dropdown/options` по hex уже проверяется `field/focus` и `tree/selected`, поэтому в test можно не повторять (или дедуплицировать внутри теста по hex — на выбор исполнителя, но проще явно дописать 7 новых).
- Дополнительно в шаге 2 полезен небольшой SimulationScreen-тест в `internal/tui` на реальные ячейки после правок (выбранная строка дерева с маркерами и group label; выбранный кейс `Cases`; выделенный текст logic editor) — подтверждает, что TUI не перекрашивает ячейки обратно в нарушающую контраст пару.

## 4. Решение по диагностике пользовательских тем при загрузке

### Решение: отклонять файл пользовательской темы ошибкой загрузки (не «принять и молча предупредить»)

Обоснование и путь ошибки до пользователя:
1. `internal/theme/load.go` уже возвращает `error` на невалидное содержимое (`invalid color`, пустое имя, неизвестное поле) и считает такую тему непригодной. Провал контраста — тот же класс дефекта файла («битая пользовательская тема» по формулировке задачи).
2. Приложение не падает и не остаётся без темы: `NewWithOptions` (`internal/tui/app.go:167-170`) при `themeErr != nil` переходит на `theme.Builtins()`, `resolveAppTheme` выбирает встроенный `Default()` и **сохраняет исходный `themeErr`** (`app.go:224-232`), после чего `app.go:215-216` вызывает `app.setError(themeErr)`. Пользователь видит полное сообщение в статусной строке при запуске (механизм уже покрыт паттерном тестов `theme_warning_test.go`), при этом встроенные темы и запуск TUI работают.
3. В UX-харнессе `loadUXFixtureThemes` (`ux_app.go:146-149`) оборачивает ошибку `theme.LoadCustom` в `load UX fixture themes: ...` и возвращает её из `NewUXApp` — плохой fixture theme в UX-тесте падает явно с полной диагностикой.

### Формат и место проверки

- В `internal/theme` (новый небольшой файл `contrast.go` или рядом с `load.go`) разместить общую функцию пар `textContrastPairs(t Theme) []textContrastPair` (16 пар из таблицы раздела 3) и проверку `lowContrastFailures(t Theme) []string`:
  - проходит по парам в порядке списка, **дедуплицирует по неупорядоченной hex-паре цветов** для данной темы (чтобы одинаковый fg/bg в разных семантических ролях выводился один раз), считает `contrastRatio(fg, bg)` (WCAG функцию вынести из `theme_test.go:237-255` в production-файл пакета `theme`, а тест пусть вызывает её — единая реализация, не копия);
  - для каждой проваленной пары формирует строку вида: `tertiary/text: fg=#7f849c on bg=#1e1e2e ratio=4.44 (need >=4.5)` — содержит имя пары, hex fg, hex bg и ratio с 2 знаками.
- Вызывать проверку в `loadFile` (`internal/theme/load.go`) после применения всех YAML-переопределений и перед `return custom, nil`:
  - при наличии провалов возвращать `Theme{}, fmt.Errorf("theme %s (%s) low contrast text pairs: %s", custom.Name, path, strings.Join(failures, "; "))` (либо в стиле соседних сообщений `theme %s has low-contrast text pair(s): ...` — главное наличие **имени темы** и **имён/hex пар с ratio**).
  - Проверять **итоговую структуру `custom`** после наследования от `Default()`: так диагностируются и явные YAML-цвета, и поля, оставшиеся по умолчанию (например, `muted`/`tertiary-text` не заданы в YAML и унаследованы на чужом фоне), и пара `InverseText on PrimaryText` для кастомного `primary-text`.
  - Использовать именно 16 фактических пар, а не все 15 строк старого теста: старые `selector` (`SecondaryText on ContrastBg`) и `selector/options` (`ContrastSecondaryText on ContrastBg`) в реальных виджетах после styleForm не рисуются — отклонять пользовательскую тему за невидимые комбинации несправедливо. Не применять и не-ratio инварианты `ButtonBackground != ContrastBg` к пользовательским темам как ошибку контраста (это стилевое различие фонов кнопок для встроенных тем, не порог читаемости текста).
  - Порог валидации одинаков со встроенными темами — **4.5:1** (никакого отдельного более слабого порога 4.0).
- Пользовательские темы при изменении палитры `Default()` автоматически наследуют новый `Default().Styles.TertiaryTextColor` (`ColorGray`), поэтому дефолтный Tertiary больше не `ColorGreen` #008000. `InverseTextColor` у кастомных по умолчанию остаётся `ColorBlue`, но проверяется на фактическом фоне `PrimaryText`.

### Существующие фикстуры тестов/сценариев, которые нужно привести к контрастным значениям в шаге 3

Это тестовые данные, выбранные раньше произвольно для проверки приоритета XDG или персистентности — валидация их законно отклонит. В шаге 3 обновить значения и точные assert'ы, не ослабляя сам смысл тестов:

1. `internal/theme/theme_test.go` (`TestLoadCustomThemesAndXDGPriority`, строки 131-152):
   - `accent: '#010203'` → контрастный на Default-фоне цвет, например `'#80c0ff'` (все пары с ним на Default проверить прогоном тестов);
   - `muted: '#445566'` → `'#b0b0b0'`, и проверку строки 148 изменить на `tcell.GetColor("#b0b0b0")`;
   - `primary-text: '#112233'` → `'#e0e0e0'` (не равно Default `#ffffff`, проверка `!= Default().PrimaryTextColor` в строке 151 сохраняется и остаётся верной).
2. `internal/theme/theme_test.go` (`TestSystemThemePriorityFollowsXDGDirectoryOrder`, строки 164-178): `accent: '#010203'` и `'#112233'` → например `'#80c0ff'` и `'#60b0ff'`, обновить ожидание `shared.Accent != tcell.GetColor(...)` в строке 178 на новое значение high-priority.
3. `internal/tui/settings_test.go:399` (`TestCustomThemeSelectionPersistsAcrossRuns`): тема `personal` с `primitive-background: '#010203'` и `highlight: '#112233'` — `Highlight` на таком тёмном фоне проваливает `status` (около 1.2:1). Заменить `highlight` на светлый контрастный (например `'#f0c060'` или `'#a1b2c3'`) и при прогоне убедиться, что остальные наследуемые поля проходят 16 пар.
4. `internal/tui/ux_app_test.go:304` (`TestUXAppLoadsCustomThemeFixture`): Ocean с `primitive-background: "#010203"` и `accent: "#040506"` — заменить `accent` на контрастный (например `"#66c0d0"`). Остальные поля наследуют обновлённый Default на почти чёрном фоне (`dropdown/primary-more` для white on MoreContrast `#008000` = 5.14 проходит) — проверить тестом.
5. `.tasking/ux/scenarios/change-theme.yaml` (строки 15-23, fixture theme `ocean`): для сохранения того же вида Ocean (тёмно-синий фон, голубой primary, голубой accent, жёлтый highlight) дописать в `content:` три недостающих поля (проверены расчётом):
   ```yaml
   muted: '#909090'
   tertiary-text: '#909090'
   more-contrast-background: '#283848'
   error: '#ff6b6b'
   ```
   С ними все 16 пар проходят: `muted`/`tertiary` = 5.17 на `#102030`, `Primary on MoreContrast` = 10.33, `error` = 5.95, остальные проверенные Ocean-пары >= 5.32. Меняется цвет `muted` и error и добавляется более светлый фон выбранных dropdown — это ожидаемое визуальное изменение кастомной темы, поэтому baseline `change-theme` обновляется в финальном шаге 4 (там и стоит обновление change-theme baseline).

В шаге 3 также добавить тесты в `internal/theme`:
- валидная пользовательская тема (полная и частичная с контрастными переопределениями) загружается без ошибки;
- проваленная пользовательская тема возвращает `error`: `err != nil`, `strings.Contains(err.Error(), "<theme name>")`, содержит название/hex проваленной пары и дробный контраст (например `"ratio="`), перечисляет НЕСКОЛЬКО проваленных пар за один запуск (агрегация всех провалов, а не только первого);
- проверка через `loadFile`/`LoadCustom` с путём файла.

## 5. Обоснованные исключения и вынесенные за пределы задачи находки

1. **Markdown CodeBlock chroma-токены** — НЕ входят в список пар шага 2 и НЕ проверяются как ошибка пользовательской темы в шаге 3, потому что это жёсткие hex цвета внешних chroma-стилей (`monokai`/`pygments`), а не семантические цвета `Theme`/`tview.Styles`, и они не перечислены в исходной матрице родителя. Базовый текст CodeBlock (`PrimaryText on ContrastBg`) и inline `Code` (`Highlight on ContrastBg`) уже проверяются парами `field/display` и `focus/marker`.
   Замеренные провалы chroma-токенов на `ContrastBackgroundColor` вынесены в отдельную задачу **`TSK-01MB3DB2MMGMFF3MG7J1CSBEK7`** (priority 50, под той же историей): monokai проваливается на default (min 1.01, 5/13 токенов), dark (min 2.42), frappe (1.09), macchiato (1.29), mocha (1.45); pygments проваливается на latte (Keyword 3.33, String 4.09, Number/Operator 3.72, Comment 2.94); только light pygments проходит (>= 4.54). Это честнее, чем молча объявлять матрицу «вся текстовая пара» полной, и не блокирует исправление палитры.
2. **Disabled standalone `InputField` `note`** (read-only run после удаления плана, `regression_run.go:307`) и поля, отключённые через UX-харнесс: tview красит их на `field.backgroundColor` = `tcell.ColorDefault` (фон терминала, без фиксированного hex). Из численной таблицы исключено с обоснованием (цвет фона задаётся терминалом пользователя, а не темой Tasking); fg остаётся `PrimaryTextColor`.
3. **Декоративные/не-текстовые элементы** (цвет рамок `BorderColor`, линии дерева `GraphicsColor` без текста, скроллбары) не требуют текстового порога 4.5:1 и в матрицу текста не включены. `GraphicsColor` включён только там, где он реально текстом (маркер Kind story и lisp скобки/операторы на `PrimitiveBg`).
4. **Несфокусируемые / не рисуемые строки старого теста**: `selector` (`SecondaryText on ContrastBg`) и `selector/options` (`ContrastSecondaryText on ContrastBg`) остаются в существующем тесте (не трогаем), но исключены из валидации пользовательских тем, так как в реальных экранах на этих фонах не рисуются (подтверждено шагом 0).
5. **`Error` label при валидации форм**: после исправления шага 2 пара `Error on PrimitiveBg` проходит, но сам цвет подписи сейчас перезаписывается `focusedForm.Draw` — заведён отдельный баг **`BUG-01MB3DB33C4KEH5KZ387SZVBZQ`**, чтобы не раздувать шаг 2 правками рендеринга форм.

## 6. Проверка после шага 2 (чек-лист для исполнителя)

- Все 7 встроенных тем проходят `TestBuiltinControlContrast` (15 старых + 7 новых строк, без дублей по именам) — ожидаемые минимумы в таблице раздела 3.
- SimulationScreen проверка реальных цветов ячеек (fg/bg) подтверждает: на выбранной строке дерева нет inline-fg поверх MoreContrastBg; на выбранном кейсе `Cases` fg=PrimitiveBg bg=PrimaryText; в выделенном тексте logic editor остаются ячейки с fg=PrimitiveBg bg=PrimaryText (нет Primary-on-Primary и нет Accent-on-Primary).
- Визуальный характер тем сохранён: Catppuccin фоны не меняются вообще, цветовые коррекции только у приглушённого Tertiary и (на светлых темах) синевато-бирюзовых/фиолетового акцентов; latte `Mauve` — официальный Catppuccin-акцент. Финальные tape/GIF и baselines перезаписывает шаг 4 после стабилизации значений.
