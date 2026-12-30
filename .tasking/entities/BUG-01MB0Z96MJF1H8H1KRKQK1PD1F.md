---
schema: 1
id: BUG-01MB0Z96MJF1H8H1KRKQK1PD1F
kind: bug
title: Подчеркивание ссылки в Markdown не ограничивается ссылкой и продолжается до конца текста
priority: 40
parent: TSK-01MA275D4RN548T2ARYHAX7RDN
result: |-
    Исправлено и закоммичено коммитом `02bccd9` (`fix(tui): bound Markdown link underline to the URL span`). Подчёркивание ссылок сохранено (вариант удаления Underline из стиля markdownStyles НЕ использовался), апстрим-патч tview без vendor'инга не потребовался — применён точечный фикс на стороне Tasking.

    ## Причина (подтверждена по коду tview v0.42.0 и tcell v2.13.10 и эмпирически на SimulationScreen)
    - `renderMarkdownUncached` выводит `tview.TranslateANSI(...)` теги вида `[::u]https://example.com[-:-:-]` (или `[#color::u]`).
    - В парсере тегов tview `tagStateAttributes` флаг `'u'` вызывает `tStyle.Underline(true)` — ставит и `ulStyle = UnderlineStyleSolid`, и `attrs |= AttrUnderline`. Но сброс `-` в `tagStateStartAttributes` (`[-]`/`[-:-:-]`) и последующий `tStyle.Attributes(a)` в конце разбора флагов вызывают только `Style.Attributes(...)` — она перезаписывает ТОЛЬКО битмаску `attrs` и не трогает `ulStyle`.
    - tcell при выводе на терминал рисует подчёркивание по `ulStyle != UnderlineStyleNone` (`tscreen.go:541`), поэтому `ulStyle=UnderlineStyleSolid` оставался у всех последующих ячеек вплоть до конца текста. Якорь `a` в `tagStateAttributes` снимался с `tStyle.Decompose()` до цикла флагов, поэтому флаг `U` — единственный флаг, который вызывает `Style.Underline(false)` и сбрасывает `ulStyle = UnderlineStyleNone` (`tcell/style.go:152-154`).
    - Дополнительно выяснено: `tview.TranslateANSI` сам не эмитит флаг `U` никогда (хранит только строчные буквы атрибутов в `a.attributes`), а для SGR `24` (underline off без других атрибутов/цветов) может вообще не вывести тег. Однако реальный рендер glamour вокруг URL закрывает ссылку полным `\x1b[0m` сразу после URL — `TranslateANSI` всегда ставит тег сброса `[-:-:-]` (или следующий цветовой/атрибутивный тег) непосредственно за URL. Эмпирически на SimulationScreen проверено: `[-:-:U]` и `[-:-:-][::U]` корректно сбрасывают `ulStyle` (подчёркнутыми остаются только символы URL), а вариант `[::-U]` невалиден и печатается буквально — поэтому форма тега выбрана по результатам прогона, а не наугад.

    ## Выбранное решение
    1. В `internal/tui/markdown.go` добавлен общий helper `closeUnderlineTags(translated string) string`:
       - Сканирует вывод `tview.TranslateANSI` по тегам стилей, распознавая формат тегов TranslateANSI (`tviewStyleTagRE`: `[fg:bg]` / `[fg:bg:attrs]` с hex/`-`/именованными цветами и строчными атрибутами).
       - Отслеживает состояние открытого подчёркивания: тег с атрибутом `u` (без `-`) открывает подчёркивание; тег с `U` закрывает. Следующий тег после открытого подчёркивания, который НЕ включает подчёркивание заново (тег сброса `[-:-:-]` или очередной тег цвета/атрибутов на границе ссылки), НЕ переписывается — вставляется нейтральный валидный тег `[::U]` сразу после него. Если строка обрывается с открытым подчёркиванием — `[::U]` дописывается в конец.
       - Свойства: неразрушающая вставка (исходные теги и текст не меняются вообще — проверено тестом, что литеральные скобки в возвращаемой строке сохраняются дословно; независимо от того, съест ли tview сам литеральные скобки под `DynamicColors`, это вне зоны фикса); `[::U]` сохраняет текущие цвета fg/bg (формат пустых fg/bg `[::...]` — родной для TranslateANSI); не закрывает подчёркивание преждевременно, если подчёркивание продолжается на следующем участке с `u`.
    2. В `internal/tui/markdown_cache.go` `renderMarkdownUncached` теперь возвращает `closeUnderlineTags(tview.TranslateANSI(normalizeANSIAttributes(rendered)))`. Это ЕДИНСТВЕННАЯ точка `TranslateANSI` во всём `internal/tui` (проверено grep'ом), поэтому фикс покрывает сразу все места рендеринга Markdown в TextView: панель Details, «Готовая к работе», предпросмотр поиска, просмотрщик документов, Ctrl+P-превью форм, планы регрессий и др. LRU-кэш `renderMarkdown` кэширует уже исправленный результат, поэтому в устоявшемся пути (cache hit) дополнительная работа выполняется один раз на ключ кэша.

    ## Проверки
    - Новые регрессионные тесты `internal/tui/markdown_underline_test.go`:
      - `TestMarkdownLinkUnderlineDoesNotLeak` — точный пример из диагностики задачи на 80×24: раньше 228 ячеек с подчёркиванием до конца текста; теперь ровно 19 ячеек подчёркивания (по числу символов `https://example.com`), объединённый текст подчёркнутых ячеек = ровно `"https://example.com"`, проверены и `GetUnderlineStyle()` и бит `AttrUnderline` — ни одной ячейки после URL не подчёркнуто, оформление URL подчёркиванием сохранено.
      - `TestMarkdownMultipleLinksKeepUnderlineWithinURLs` — две ссылки с обычным текстом, `**bold**` и `` `code` `` между ними на трёх темах (`default`, `light`, `catppuccin-macchiato`) на SimulationScreen: подчёркнуты ровно `"https://one.examplehttps://two.example"`, текст между ними и после них без подчёркивания.
      - `TestCloseUnderlineTagsPreservesNonStyleBracketsAndTrailingOpen` — юнит-проверка helper на выводе `TranslateANSI`: литеральные скобки в возвращаемой строке сохранены, на экране подчёркнут только URL, последующий текст не подчёркнут.
      - Все прошли также под `-race` (`go test -race ./internal/tui -run 'Underline|Markdown' -count=1`), а существующие тесты кэша Markdown (`TestRenderMarkdownCacheMatchesUncached` и др.) и Markdown Details/документов зелёные.
    - Стандартные проверки: `gofmt`, `go test ./...`, `go test -race ./...`, `go vet ./...`, `go build .` — все прошли (бинарник `./tasking` после проверки удалён). Новых строк l10n нет.
    - UX-влияние и записи: tape/GIF не содержат Markdown-ссылок (`grep` по `docs/images/*.tape`), поэтому перезапись GIF не требуется. Сценарии с ссылками — `details-markdown` (baseline отсутствует) и `documents-markdown-view` (baseline есть). На нестейлом MCP (`server_stale=false`, server_commit `02bccd9`, пересобран и перезапущен) выполнены `tasking_ux_replay` baseline `documents-markdown-view` → отчёт `RPT-01MB3S007K5BH1ATVFAJN7SYQM` (`goal_achieved=true` = source, 14/14 критериев `same=true`, включая `document_link`) и `tasking_ux_compare`: `new=[]`, `regressed=[]`, `fixed=[]`, `incompatibilities=[]`, `delta.goal_changed=false`, все `delta` метрик = 0, `unchanged` совпадают с прежними 2 находками baseline. Ложных расхождений нет — baseline не перезаписывался за ненадобностью. Рабочее дерево git чистое.
created_at: 2026-12-29T13:19:22.770022539Z
updated_at: 2026-12-30T15:27:41.055915247Z
completed_at: 2026-12-30T15:27:41.055915247Z
reopened_at: null
deleted_at: null
---

## Наблюдаемое поведение

В любом месте, где Markdown рендерится в TextView (панель Details главного экрана, «Готовая к работе», предпросмотр поиска, просмотрщик документов, Ctrl+P-превью форм, планы регрессий и др.), если текст содержит ссылку `[текст](url)`, подчеркивание ссылки не заканчивается в конце ссылки: подчёркнутым остаётся весь последующий текст до конца содержимого, включая следующие абзацы.

## Ожидаемое поведение

Подчеркивание применяется только к ссылке (в текущем оформлении glamour — к URL, дописываемому после текста ссылки); весь последующий текст отображается обычным начертанием.

## Диагностика (воспроизведено 2026-12-29 на HEAD)

- `renderMarkdown("See [Tasking](https://example.com) for details.\n\nSecond paragraph without link.", 80, default)` → TextView (`SetWrap(true).SetDynamicColors(true)`) → SimulationScreen 80×24: 228 ячеек с `GetUnderlineStyle() != UnderlineStyleNone` — от URL до конца всего текста, включая второй абзац («Second paragraph without link.» подчёркнут).
- Стилевые теги, приходящие в TextView, корректны: `[#00ffff::u]https://example.com[-:-:-][#ffffff::-] for …` — сброс `[-:-:-]` стоит сразу после ссылки. Значит, дело не в `normalizeANSIAttributes`/`renderMarkdown` (internal/tui/markdown.go, markdown_cache.go:95-111) и не в кэше рендера — теги на входе TextView правильные, а подчеркивание «течёт» при отрисовке.
- Причина — парсер стилевых тегов tview v0.42.0 (strings.go, состояния tagStateStartAttributes/tagStateAttributes): флаг `u` обрабатывается вызовом `tStyle.Underline(true)`, который в tcell v2.13 выставляет и `attrs |= AttrUnderline`, и `ulStyle = UnderlineStyleSolid`. Но ветки сброса вызывают только `tStyle.Attributes(...)`, а tcell `Attributes()` перезаписывает лишь attrs, не трогая ulStyle: (а) сброс `[-]` → `tStyle = tStyle.Attributes(state.initialAttributes)`; (б) конец разбора флагов → `tStyle = tStyle.Attributes(a)`, где `a` снят Decompose до цикла, из-за чего с ячеек ссылки вдобавок снимается сам AttrUnderline при живом ulStyle. tcell рисует подчеркивание по `ulStyle != UnderlineStyleNone` (tscreen.go:541), поэтому после первой `::u`-метки ulStyle=Solid остаётся у всех последующих ячеек — гасит его только явный `U`-флаг, который никто не эмитит. Цвет и bold сбрасываются корректно, «течёт» только подчеркивание.

## Влияние

Высокое для читаемости: весь текст после первой ссылки в описании/результате/документе подчёркнут; затронуты все экраны с renderMarkdown. Данные не портятся.

## Возможное решение (выбрать при выполнении)

- Точечный фикс на стороне Tasking: постобработка вывода `tview.TranslateANSI` в renderMarkdownUncached — после `::u`-тега вставлять явный `U` в следующий сброс (или заменять `[-:-:-]` на `[…::U]`) в общем helper'е с тестами.
- Либо апстрим-репорт/фикс в tview: сброс атрибутов в парсере тегов должен гасить ulStyle.
- Временная мера — убрать `Underline` из Link/URL-стиля markdownStyles (internal/tui/markdown_cache.go:129), но это потеря оформления.
- Регрессионный тест: SimulationScreen — после ссылки в тексте нет ячеек с `GetUnderlineStyle() != none` (сейчас 228), подчеркивание только в границах URL.

## Файлинг

Заведено по обратной связи оператора (наблюдение в TUI 2026-12-29); воспроизведение и диагностика выполнены при файлинге.
