---
schema: 1
id: BUG-01MB3KRBP2K3B4BQ3S2K44K11C
kind: bug
title: Ползунок scrollableTextArea рисуется на labelWidth колонок левее правого края поля и перекрывает текст
priority: 40
parent: TSK-01MAPR05HCX0CKBRJKKQJGDSSQ
related_to:
    - SUB-01MAXZYD96Q9YG7542J2H76SW3
result: |-
    Исправлено в коммите `6fd6ec5` (`fix(tui): place text area scrollbar at right field edge without covering text`, файлы `internal/tui/textarea.go` и новый `internal/tui/textarea_scrollbar_test.go`).

    Причина: `textViewport()` уменьшал `width` на `labelWidth`, но не сдвигал `x` на `labelWidth`, поэтому `barX = x + width - 1` попадал на ~102 колонку вместо правого края поля (~116). Дополнительно колонка ползунка не была зарезервирована отдельно от текста (TextArea переносил текст на всю ширину поля вплоть до col 116), а `totalHeight` считался через `tview.WordWrap`, который снимает style-теги и иначе разбивает строки, чем внутренний `extendLines` tview TextArea.

    Решение:
    1. `textViewport()` теперь возвращает `x = innerX + labelWidth` (начало текста после подписи, точно как в `tview.TextArea.Draw`) и ширину поля без подписи (с учётом `GetFieldWidth()`/`GetFieldHeight()`).
    2. При включённой настройке `scrollbars` и ширине поля > 1 крайняя колонка поля резервируется под трек ползунка: текст переносится и рисуется в `width-1` колонках (через временный `SetSize(height, width-1)` только на время `TextArea.Draw` с последующим восстановлением `GetFieldHeight()/GetFieldWidth()` — так `lastWidth`/`lastHeight` и курсорная навигация/PgDn используют ту же ширину, что и отрисовка, а внешняя `GetFieldWidth()` для `focusedForm` не меняется). Ползунок `┃` рисуется на `barX = x + width - 1` (на 1 колонку левее правого маркера фокуса `┃` в col 117 — ровно на правом крае области ввода, вне колонок текста, поэтому не затирает ни одного символа). Колонка трека закрашивается фоном поля (`GetTextStyle()`), поэтому фоновая заливка поля остаётся сплошной до правого маркера (сохранены тесты зон `focused_form_test.go`), стиль самого thumb — foreground `Muted` на фоне поля. Ширина переноса не зависит от того, переполнен ли текст в данный момент — при появлении/исчезновении ползунка текст не «прыгает». При `scrollbars=false` колонка не резервируется и текст занимает всю ширину поля без ползунка.
    3. `totalHeight` считается новой функцией `textAreaLineCount(text, textWidth)` на `uniseg.StepString` с начальным `state = -1` (как `pos[2] = -1` в `lineStarts[0]` tview), повторяющей логику `extendLines` (табуляция `TabSize`, `LineMustBreak`/`LineCanBreak`, разрыв по последнему `lastLineBreak` или `lastGraphemeBreak`).

    Проверки:
    - Точность `textAreaLineCount` сверена с реальной длиной `lineStarts` `tview.TextArea` после `Draw` (через `reflect.Len`, без unsafe) на 45 комбинациях ширин (7, 19, 37, 64, 101) и текстов (пустой, завершающий `\n`, длинные слова, пробелы, похожие на теги `[red]` строки, табы, Unicode, 400+ цифр) — полное совпадение. Первая версия теста выявила важную деталь: начальный state uniseg должен быть `-1`, иначе на первом кластере ложно срабатывает `LineCanBreak` и на чистых цифрах получается лишний разрыв — исправлено и покрыто тестом.
    - Новый `TestScrollableTextAreaScrollbarAtRightEdgeWithoutOverlappingText` на SimulationScreen 120×40 и 80×24: многострочное поле `entity-form.description` с длинными строками >100 символов и смешанными короткими строками — `x` viewport смещён ровно на `labelWidth`, thumb на `barX = x+width-1`, правый маркер фокуса на `barX+1`, все 100% ячеек текста слева от `barX` содержат ожидаемые символы исходного текста (ни один не перезаписан `┃`), thumb сдвигается после PgDn, при `scrollbars=false` ползунок отсутствует и текст использует полную ширину, короткий текст ползунка не показывает (плюс существующий `TestEntityDescriptionOpensAtStartWithResponsiveScrollbar` на тех же размерах).
    - `TestScrollableTextAreasAcrossForms` (все 16 форм на 120×40 и 80×24), все тесты `focused_form` зон и весь `internal/tui` зелёные.
    - Стандартные проверки: `gofmt` чисто, `go test ./...`, `go test -race ./...`, `go vet ./...`, `go build .` прошли; покрытие 85.1% (порог 60%, `internal/tui` 85.9%). Коммит сделан; рабочее дерево чистое, временные `./tasking` и `coverage.out` удалены.
    - Документация `docs/keyboard-controls.md` уже описывает наблюдаемое поведение («a `┃` thumb appears on the right edge of the editing area»), менять не потребовалось.
    - UX baselines и GIF: MCP-сервер перезапущен из свежего бинарника, `tasking_server_info` → `server_stale=false` (`server_commit == 6fd6ec5`). Прогнаны `tasking_ux_replay` и `tasking_ux_compare` по всем 21 baseline: в `compare` `regressed=[]` и `new=[]` у всех 21, в критериях `same` ни одного расхождения из-за ползунка/переноса текста. Изменение видимого вида в baseline-кадрах не проявилось, поэтому baselines не перезаписывались. Все 7 tape-скриптов проверены: ни в одном кадре не показывается переполненное `scrollableTextArea` (короткие поля, TextView-превью, редактор логики) — перезапись GIF не требуется.
    - Замеченные сторонние несоответствия при replay (падающие критерии `delete-confirm-cancel`, `find-and-edit-task`, `move-entity`, `trash-restore`, `regression-plan-newcomer` и ошибка `unknown UX control "entity-form.result"` на шаге 11 `complete-reopen-hierarchy`) воспроизводятся не из-за этого исправления: `ux_compare` против baselines даёт пустые `regressed`/`new`; смещение строк дерева и `unknown UX control` связаны с уже открытыми багами утечки пользовательских групп/конфига в UX-сессии (`BUG-01MB0C599W5YERD9AZQXWB85X9`, `BUG-01MB3KN88G31NB6SRGW8FRW35K`) и отслеживаются в существующих задачах (в т.ч. родителе `TSK-01MB0V3HX253NQXB0NM7VRA72F`), поэтому дубликаты багов не созданы.
created_at: 2026-12-30T13:55:39.842490253Z
updated_at: 2026-12-30T16:04:26.213821669Z
completed_at: 2026-12-30T16:04:26.213821669Z
reopened_at: null
deleted_at: null
---

## Наблюдаемое поведение (живая UX-сессия 2026-12-30, UXS-01MB3KPRKZNJQ4NQXBJAVVVC96, 120×40)

В форме сущности поле `entity-form.description` с 40 строками текста показывает ползунок `┃` не на правом крае области ввода, а посреди текста — на 14 колонок левее правого края, перекрывая символы длинных строк. Справа от ползунка видна пустая полоса из ~14 знакомест до правой отметки фокуса.

Пример строк экрана (col 0 — внешняя рамка `║` формы; правая отметка фокуса `┃` на col 117):
```
║              ┃L26 line twenty-six of description                                                  ┃              ┃ ║
║              ┃L27 line twenty-seven of description                                                  ┃              ┃ ║
```
- Левая отметка фокуса `┃` на col 14, текст начинается на col 16 (`L27 ...`).
- Ползунок прокрутки `┃` рисуется на col 102 (сразу после ~85 символьных позиций текста), а текст поля в tview TextArea идёт до col 116. При более длинной строке (>86 символов от начала области ввода) ползунок затирает символ текста на своей колонке.

## Причина (проверена по коду)

`internal/tui/textarea.go`, метод `textViewport()`:
```go
x, y, width, height := a.GetInnerRect()
labelWidth := a.GetLabelWidth() // при 0 — ширина подписи, для "Description: " около 14 колонок
...
width -= labelWidth
if fieldWidth := a.GetFieldWidth(); fieldWidth > 0 && fieldWidth < width { ... }
...
return x, y, width, height
```
`width` уменьшается на `labelWidth` (ширина текстовой области без подписи), а возвращаемый `x` остаётся исходным `x` из `GetInnerRect()` (начало подписи/элемента, col 2), БЕЗ сдвига на `labelWidth` (начало области ввода — col 16).

В `Draw` используется `barX := x + width - 1` — получается `2 + (116 - 14) - 1 = 101/102` вместо правого края области ввода (`16 + 101 - 1 = 116`).

Дополнительно проверить: нужна ли `barX` в самой правой колонке области ввода (чтобы tview TextArea не рисовал туда текст или ползунок заменял символ только на последнем знакоместе, либо резервировать колонку под ползунок), и совпадает ли `width` в `verticalScrollbar()` (`tview.WordWrap(a.GetText(), width)`) с фактической шириной переноса строк в tview TextArea, чтобы `totalHeight` и высота ползунка считались по той же ширине, по которой реально рисует текст `TextArea` (учесть отметку/скроллбар справа и тяжёлые бары фокуса в `focusedForm`, которые занимают крайние знакоместа).

## Проверки

- tcell.SimulationScreen 120×40 и 80×24: у многострочного поля с длинными (>100 символов) и короткими строками ползунок `┃` стоит в ожидаемой колонке правого края области ввода, не перекрывает видимые символы текста, смещён на labelWidth относительно подписи; при `scrollbars=false` не рисуется; thumb двигается при PgDn.
