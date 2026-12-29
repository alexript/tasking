---
schema: 1
id: BUG-01MAYKSRVTRA6R81QZE98CKK6E
kind: bug
title: Фон поля редактирования заливает подпись и пустое место справа от поля
priority: 30
parent: TSK-01MAPR05HCX0CKBRJKKQJGDSSQ
result: |-
    Исправлено, коммит 5fe779d (кеш: полный тест 84.9%≥60%, race tui/theme/ux — ok после одного флака, vet/build/gofmt чисто, UX baselines перезаписаны, GIF перезаписаны).

    ## Механизм новой схемы фонов (зафиксированное решение)

    - Обёртка focusedForm.Draw (internal/tui/focused_form.go) больше не заливает строку элемента ContrastBackgroundColor. После Form.Draw каждый видимый элемент перерисовывается с SetFormAttributes(labelWidth, labelColor, PrimitiveBackgroundColor, PrimaryTextColor, ContrastBackgroundColor): третий аргумент — фон БОКСА элемента (подпись + пустое место правее поля) = фон формы; пятый — фон области ввода = ContrastBackgroundColor. tview сам красит поле (textStyle bg), подпись наследует фон бокса (maintainBackground), правое место width-limited полей остаётся на фоне бокса.
    - setItemBandBackground и полная заливка строки удалены целиком.
    - Разделение соседних полей (цель TSK-01MAPR05HCX0CKBRJKKQJGDSSQ) — узкий разделитель на месте бывшей ленты: drawFieldSeparator рисует '│' (Muted на фоне формы) в зазоре «подпись|поле» (колонка fieldX-1) на ВСЕХ строках нефокусного элемента, включая многострочные TextArea; у сфокусированного элемента в той же колонке — штатные тяжёлые отметки '┃' Highlight (drawFocusMarkers, без изменений). Граница «поле/не-поле» для width-limited полей очевидна по смене фона; автоширинные поля тянутся до зарезервированной правой колонки, как прежде.
    - Горизонтальной границы между вертикально смежными областями ввода в плотных формах без затраты строк быть не может (геометрия знакомест); лента её тоже не давала (заливка была однотонной) — здесь ничего не потеряно. Дальнейшее усиление разделения (групповые разделители/чередование) — в открытой TSK-01MAPR05HCX0CKBRJKKQJGDSSQ.
    - Согласование с TSK-01MAY10R78ZFBDFHZZJAK0TZSN: отметки фокуса ('┃', Highlight на ContrastBackgroundColor, guard-пара focus/marker) не менялись и остаются читаемыми; колонка отметок совпадает с колонкой разделителя (нефокус — тонкая линия, фокус — тяжёлые бары).
    - Побочный фикс в рамках «фон применяется к области ввода»: сфокусированный ЗАКРЫТЫЙ DropDown рисовал tview-дефолтный инвертированный стиль (bg=PrimaryTextColor); заменён на семантическую пару «Primary на MoreContrastBackgroundColor» (guard-пара field/focus) в dropDownView.Draw — единая точка для всех дропдаунов.
    - Disabled-поля (TextArea/InputField) теперь рендерятся на фоне формы (tview использует t.backgroundColor для disabled) — читаемое текст-на-форме вместо «псевдополя»; изменение осознанное.

    ## Тесты

    - focused_form_test.go переписан: requireFormFieldZones проверяет по клеткам каждой видимой строки: зона подписи/правое место = PrimitiveBackgroundColor, область ввода (с учётом фактической ширины дропдауна = longest option + 2 от префикса) = ContrastBackgroundColor (сфокусированный дропдаун — MoreContrastBackgroundColor), маркеры/разделитель на месте; Tab/Backtab-циклы и согласованность entity/settings/search на 120×40 и 80×24. requireFocusMarkers допускает деградацию в узкой панели (width≤labelWidth+1).
    - Guard-тест TestBuiltinControlContrast (internal/theme): добавлена пара field/separator (Muted на PrimitiveBackgroundColor) — все 7 встроенных тем зелёные; пары label/focus/marker/field-display без деградации.
    - Полный go test ./... зелёный; go test -race ./internal/tui ./internal/theme ./internal/ux — ok (первый прогон tui упал один раз флаком без сохранённого лога, два повторных полных прогона чистые); go vet, go build, gofmt — чисто; покрытие 84.9% (порог 60%).

    ## UX-обязательства AGENTS.md

    - Перезаписаны baselines затронутых сценариев из свежих finished-replay-прогонов на пересобранном бинарнике (server_stale=false): change-theme, settings-display, create-first-task, find-and-edit-task, move-entity, search-group-sort, grouping-newcomer, search-fuzzy-unicode (tasking_ux_save_baseline, авто-коммиты e8f5e07..857b3b8).
    - Сценарии без focusedForm-форм (delete-confirm-cancel — модалка, dependencies-edit, tree-*, ready-work-*, documents, dependency-readiness, complete-reopen) не меняли наблюдаемый вид — не тронуты.
    - Перезаписаны tape/GIF: demo, settings, entity-lifecycle, navigation, regression-plans, ux-resources, logic (vhs, проверены по кадру/пикселям — Base-фон подписи, Surface0-фон полей).
    - docs/configuration.md дополнен описанием зонирования фона форм; README/keyboard-controls правки не требовали (описание отметок фокуса осталось точным).

    ## Попутные затруднения — заведены в tasking

    - TSK-01MB0V3HX253NQXB0NM7VRA72F: перезаписать устаревшие baseline search-entity-filters и trash-restore (дивергенции replay воспроизводятся на чистом HEAD, к данному багу не относятся; search-entity-filters до-флаг и trash-restore записаны против старого вида дерева/поиска).
    - BUG-01MB0V3W5CTEQ8QFYHW3WPY5RZ: replay клика с coarse control_id теряет записанную точку (center-binding + SetFocus в injectClick) — причина дивергенции parent_filter.
    - BUG-01MB0V42XG43AJ7TNR87AM5CJ3: дропдауны без явного SetCurrentOption показывают пустое значение (noSelection="") до первого выбора — заметно на свежем экране поиска и в baseline-снимках.
created_at: 2026-12-28T15:20:13.946177608Z
updated_at: 2026-12-29T12:45:58.498069175Z
completed_at: 2026-12-29T12:45:58.498069175Z
reopened_at: null
deleted_at: null
---

## Наблюдаемое поведение (оператор, 2026-12-28)

Во всех формах на focusedForm фон поля редактирования (ContrastBackgroundColor) применяется не только к области ввода, но и к подписи поля, и к пустому месту справа от поля до края формы. Вся строка выглядит как одно сплошное редактируемое поле: не видно, где начинается и заканчивается собственно область ввода, подпись сливается с полем, а у полей с ограниченной шириной (SetFieldWidth 8/20/24/40 — формы сущностей, criteria, fixture, persona, scenario, regression case, настройки) пустое место справа выглядит растянутым полем ввода.

## Причина (проверено по коду, 2026-12-28)

Лента `focusedForm` намеренно красит всю строку элемента:

1. Заливка всей внутренней строки формы цветом ContrastBackgroundColor — internal/tui/focused_form.go:61-68 (цикл `for col := innerX; col < innerX+innerW`), включая колонки подписи и всё пространство правее поля; комментарий объясняет это разделением соседних полей при itemPadding=0.
2. `SetFormAttributes(labelWidth, labelColor, ContrastBackgroundColor, PrimaryTextColor, ContrastBackgroundColor)` — internal/tui/focused_form.go:73-79: фон подписи явно равен фону поля.
3. `setItemBandBackground(item, ContrastBackgroundColor)` — internal/tui/focused_form.go:83 (помощник 151-164): фон всего бокса элемента перекрашивается в фон поля, чтобы заливка не стиралась на колонках правее поля.

Базовый `styleForm` (internal/tui/presentation.go:216-227) задаёт подписи только цвет текста Muted, фон подписи не переопределяет — расхождение создаёт именно лента.

## Требуемое поведение

- Фон редактируемой области применяется только к области ввода поля; подпись и пространство справа от поля остаются на обычном фоне формы (PrimitiveBackgroundColor).
- Цель задачи TSK-01MAPR05HCX0CKBRJKKQJGDSSQ (визуальное разделение соседних полей без пустых строк) сохраняется: если для разделения нужен элемент на месте бывшей ленты — узкие разделители/отметки/чередование, а не сплошная заливка строки; механизм зафиксировать в result.
- Согласовать с открытой задачей боковых отметок фокуса TSK-01MAY10R78ZFBDFHZZJAK0TZSN (те же строки лент и резерв знакомест): отметки фокуса должны оставаться читаемыми при новой схеме фонов.
- У полей с ограниченной шириной граница «поле/не-поле» визуально очевидна (поле не выглядит растянутым до края формы); у растянутых автоширинных полей поведение определять тем же механизмом.

## Проверки

- tcell.SimulationScreen 120×40 и 80×24: в формах сущности, settings, agent editor и форме с фиксированной шириной полей (criteria/fixture) колонки подписи и пространство правее поля имеют фон формы, область ввода — фон поля; при Tab-переходе фона меняются предсказуемо; содержимое и hit-testing не меняются.
- Guard-тест контраста TestBuiltinControlContrast не деградирует для новых пар «подпись на фоне формы» во всех 7 встроенных темах.
- По правилам AGENTS.md наблюдаемый вид форм меняется: обновить затронутые UX-сценарии/baselines из свежих finished-прогонов и перезаписать затронутые tape/GIF (сверить список по сценариям с формами); docs дополнить, если оформление форм описано.
- Стандартные: gofmt, go test ./..., go test -race ./..., go vet ./..., go build ., coverage ≥ 60%.

## Влияние

Среднее: во всех диалоговых формах пользователь не может на глаз определить границы редактируемого поля — подпись выглядит частью поля, а пустое место справа вводит в заблуждение о ширине ввода; данные не теряются.
