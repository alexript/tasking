---
schema: 1
id: BUG-01MB0Z96MJF1H8H1KRKQK1PD1F
kind: bug
title: Подчеркивание ссылки в Markdown не ограничивается ссылкой и продолжается до конца текста
priority: 40
parent: TSK-01MA275D4RN548T2ARYHAX7RDN
created_at: 2026-12-29T13:19:22.770022539Z
updated_at: 2026-12-29T13:19:22.770022539Z
completed_at: null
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
