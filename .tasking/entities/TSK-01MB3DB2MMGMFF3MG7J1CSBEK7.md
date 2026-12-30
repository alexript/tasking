---
schema: 1
id: TSK-01MB3DB2MMGMFF3MG7J1CSBEK7
kind: task
title: Контраст синтаксиса Markdown CodeBlock (chroma monokai/pygments) на фоне ContrastBackground
priority: 50
parent: STO-01MA01WBBSR8NP2KKPSRG7X5X3
result: |-
    Выполнено без декомпозиции как атомарная задача (один механизм стилей Markdown CodeBlock в `markdown_cache.go` + палитра + guard-тесты). Коммит кода и документации: `dc947c9` (`fix(tui): use contrast-safe semantic palette for Markdown code blocks`).

    Что сделано:
    1. Собственная семантическая chroma-палитра вместо внешних `monokai`/`pygments`:
       - Новый файл `internal/tui/markdown_chroma.go`: функция `markdownChromaPalette(colors theme.Theme)` строит `chroma.StyleEntries` (31 токенная запись, включая Keyword*, Name*, LiteralString/Number, Comment, Error, Operator/Punctuation, Generic*) из семантических цветов активной темы.
       - Отбор цвета для каждой роли (`markdownTokenColor`) выбирает первый кандидат с контрастом WCAG >= 4.5 на фактическом фоне кода `ContrastBackgroundColor` через экспортированную `theme.ContrastRatio` (общая формула `internal/theme/contrast.go`); последний кандидат в каждом списке — `PrimaryTextColor`, чья пара `field/display` с `ContrastBackgroundColor` уже гарантированно >= 4.5 для всех встроенных и валидных пользовательских тем. Приоритеты сохраняют роли `lispTokenColor`: keywords/builtin — Accent→Highlight, строки — Highlight→Accent, числа — SecondaryTextColor→Highlight, комментарии — Muted→SecondaryTextColor (курсивом), Error — Error→Highlight, операторы/пунктуация — GraphicsColor→SecondaryTextColor, базовый текст — PrimaryTextColor.
    2. Устранены две скрытые проблемы сторонних библиотек, влиявшие на корректность подсветки и смену тем:
       - В `glamour v1.0.1` поле `CodeBlock.Chroma` регистрирует стиль под жёстким глобальным именем `charm` только один раз и переиспользует палитру первой темы при переключении тем. Поэтому стиль регистрируется в `chroma styles.Registry` под уникальным именем `tasking-md-<sha256>` от содержимого записей стиля, а имя передаётся в `CodeBlock.Theme`.
       - Форматтер `terminal16m` в chroma вызывает `clearBackground(style)`, срезая фон токенов (из-за чего кодовые блоки фактически рисовались на фоне панели, а не `ContrastBackgroundColor`, несмотря на `markdownStyles`). Добавлен собственный форматтер `tasking-truecolor-bg` (24-бит RGB, без квантования в xterm-256 и с сохранением `bg` токенов), зарегистрированный однократно через `sync.Once`. Пополнение `styles.Registry` происходит в `borrowRenderer` под мьютексом `markdown.mu`, который также удерживается вокруг `renderer.Render` — конкурентная запись в глобальную map chroma при чтении в `styles.Get` исключена.
       - Заодно убран неиспользуемый параметр `chromaTheme` из `borrowRenderer`.
    3. Guard-тесты (`internal/tui/markdown_code_contrast_test.go`):
       - `TestMarkdownCodeBlockContrastAllBuiltinThemes`: рисует `renderMarkdown` с fenced Go кодовым блоком в `tview.TextView` на `tcell.SimulationScreen` для всех 7 встроенных тем и проверяет КАЖДЫЙ непробельный символ кода на фоне `ContrastBackgroundColor` (сравнение цветов по `.Hex()` из-за разной битовой кодировки именованных и RGB цветов `tcell.Color`). Фактические минимальные контрасты: default 6.85, dark 5.32, light 4.77, catppuccin-latte 4.74, frappe 5.63, macchiato 5.03, mocha 5.65; во всех темах >= 2 разных цвета токенов.
       - `TestMarkdownChromaPaletteEveryTokenPassesContrast`: проверяет контраст >= 4.5 всех 30 цветовых записей палитры (включая `Error` и `GenericDeleted`, не попавшие в Go-лексер сэмпла) для 7 встроенных и пользовательской темы с намеренно низкоконтрастными акцентами на синем фоне `#0000ff`, а также детерминизм и различие имён стилей разных палитр.
       - `TestMarkdownCodeBlockCustomThemeAndSwitching`: проверяет пользовательскую тему с недостаточным контрастом акцентов и многократное переключение тем в одном процессе (custom → default → dark → custom) без утечки цветов между темами.
    4. Документация: `docs/data-model.md` (описание рендеринга fenced-блоков кода семантической контрастной палитрой темы) и продуктовый план `DOC-01MAC8TJ9VF5KXW9BJE899823Z` (разделы Markdown и матрицы контраста; обновлены через `tasking_document_update`, итоговый `git diff` файла проверен — лишних изменений нет).
    5. Проверка UX baselines и записей: единственный baseline с кодовыми блоками `documents-markdown-view` прогнан на нестейлом MCP (`server_stale=false`): `tasking_ux_replay` (`RPT-01MB44DQC5W8S30D09EKPWVCEA`) → `goal=true`, `source_goal=true`, все критерии `same`/`current_achieved`; `tasking_ux_compare` с исходным отчётом `RPT-01MB0FERVMS788YQG0QPQ303SQ` → `regressed=0`, `new=0`, `incompatibilities=[]`. Перезапись baseline не потребовалась (изменение только цветов, критерии и маршрут неизменны). Сценарий `details-markdown` baseline не имеет; в `docs/images/*.tape` кодовые блоки не показываются — GIF перезаписывать не требуется.

    Стандартные проверки (вся цепочка завершилась с `ALL_EXIT=0`): `gofmt`, `go test ./...`, `go vet ./...`, `go build`, `go test -race ./...`, покрытие `scripts/check-coverage.sh` — 86.1% (>= 60%). Временные файлы удалены, рабочее дерево чистое. После коммита бинарники `/home/alexript/go/bin/tasking` и `/home/alexript/bin/tasking` пересобраны, MCP-сервер перезапущен. Во время работы окружение столкнулось с заполнением корневого раздела кэшем сборки Go — кэш очищен штатно `go clean -cache` (~9,4 ГБ свободно), коду Tasking это не связано.
created_at: 2026-12-30T12:03:33.140363386Z
updated_at: 2026-12-30T18:58:54.006297468Z
completed_at: 2026-12-30T18:58:54.006297468Z
reopened_at: null
deleted_at: null
---

Найдено при построении матрицы контраста тем (родственная TSK-01MAXWHYK20ANBQYV72D6H8TVZ).

В markdown_code.go / markdown_cache.go `markdownStyles` выбирает сторонний chroma-стиль `monokai` или `pygments` по яркости `PrimitiveBackgroundColor` (`backgroundIsLight`), но фоном CodeBlock задаёт `ContrastBackgroundColor` (`markdown_cache.go:115-118,134-136`). Токены chroma имеют жёсткие hex цвета стиля и не связаны с семантической палитрой Theme.

Замер WCAG 2.1 (порог 4.5:1) репрезентативных токенов (Text, Keyword, KeywordType, Name, NameFunction, NameBuiltin, LiteralString, LiteralNumber, Comment, Operator, Punctuation, Error) на фактическом фоне `ContrastBackgroundColor`:
- default: monokai на `#0000ff` — 5 из 13 токенов ниже 4.5 (min 1.01: Error `#960051` = 1.01, Comment `#75715f` = 1.75, Operator = 2.27, Number = 2.45).
- dark: monokai на `#000000` — min 2.42 (Comment 4.28, Error 2.42).
- light: pygments на `#ffffff` — все 13 >= 4.54 (проходит).
- catppuccin-latte: pygments на `#ccd0da` — Keyword 3.33, LiteralString 4.09, LiteralNumber/Operator 3.72, Comment 2.94 (ниже 4.5).
- catppuccin-frappe: monokai на `#414559` — min 1.09 (5/13 провалов).
- catppuccin-macchiato: monokai на `#363a4f` — min 1.29 (5/13 провалов).
- catppuccin-mocha: monokai на `#313244` — min 1.45 (5/13 провалов).

Цель: кодовые блоки Markdown читаются во всех 7 встроенных темах (и пользовательских темах) с контрастом >= 4.5:1. Варианты решения (выбрать с проверкой): собственный chroma style, отображающий токены на семантические цвета Theme с проверенной парой на `ContrastBackgroundColor` (по аналогии с `lisp_highlight.go`), либо оформление CodeBlock без внешней chroma-палитры (единый `PrimaryTextColor` на проверенном фоне + выделение синтаксиса проверенными парами). Расширить guard-тест и обновить затронутые markdown previews / baselines при смене вида.
