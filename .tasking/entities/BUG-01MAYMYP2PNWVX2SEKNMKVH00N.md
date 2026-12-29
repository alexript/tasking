---
schema: 1
id: BUG-01MAYMYP2PNWVX2SEKNMKVH00N
kind: bug
title: Фон невыбранной кнопки совпадает с фоном редактируемого поля
priority: 30
parent: TSK-01MACYVTKP9RH7RJ201234P55F
result: |-
    ## Реализация

    Фон невыбранной кнопки выведен из ContrastBackgroundColor (фона полей) через новые семантические поля theme.Theme: ButtonBackground (yaml button-background), ButtonText (button-text), ButtonDisabledText (button-disabled-text). Кастомные темы наследуют значения темы default; ключи добавлены в fileTheme/load.go.

    Значения встроенных тем:
    - default: фон Black (PrimitiveBackgroundColor), текст Yellow (Highlight), disabled Gray (Muted);
    - dark: фон #606060 (MoreContrastBackgroundColor), текст Yellow, disabled White (PrimaryTextColor);
    - light: фон #f0f0f0, текст Black (PrimaryTextColor), disabled DimGray (Muted);
    - catppuccin (все 4): фон Base (PrimitiveBackgroundColor), текст Highlight, disabled Muted.

    Отказ от прямого использования существующих ролей обоснован замерами: Primitive==Contrast у dark/light (фон кнопки совпал бы с полем); Highlight/Muted-пары не проходят 4.5:1 на существующих поверхностях (dark: Muted на #606060 = 1.59:1; light: Teal на любом видимом не-белом фоне < 4.5:1, DimGray на #c0c0c0 = 3.55:1; frappe/mocha: Highlight на Surface1 = 3.46/3.85:1). Выбранные пары подтверждены guard-тестом: unselected от 5.9:1 (light 13.6:1), disabled от 4.8:1 (минимум — light DimGray на #f0f0f0).

    Единая точка styleForm: SetButtonTextColor/SetButtonBackgroundColor/SetButtonDisabledStyle переведены на новые поля; activated-стиль (Primitive на Highlight) не менялся. Тот же семантический набор применён к модалкам, рисовавшим Highlight на Contrast (= фон поля): lifecycle delete-confirm, logic editor (external changes, unsaved), logic rename, подтверждение сохранения UX baseline. Две формы в обход styleForm переведены на focusedForm: logic goto (Submit/Cancel) и UX baseline save (копия снапшотов, имя, Save/Cancel); для последней добавлен живой рестайл в ApplyPreferences через activeUXBaselineSave.

    ## Тесты

    - theme: TestBuiltinControlContrast расширен парами button/unselected и button/disabled (все 7 тем, порог 4.5:1) плюс проверки «фон невыбранной кнопки ≠ фон поля» и «текст disabled ≠ текст enabled».
    - tui: новый TestFormButtonsUseSemanticBackground (tcell.SimulationScreen 120×40 и 80×24): в форме сущности и в settings (ButtonBar) невыбранные кнопки лежат на ButtonBackground (≠ ContrastBackgroundColor), сфокусированная кнопка показывает activated Highlight, второй экземпляр остаётся на ButtonBackground, клик мышью по Save consumed, settings-кнопки кликабельны (существующие mouse-тесты не регрессируют).
    - Стандартные: gofmt, go test ./..., go test -race ./..., go vet ./..., go build . — зелёные; coverage 85.0% ≥ 60%.

    ## Baselines / tape / GIF

    UX-снапшоты (internal/tui/ux_snapshot.go) фиксируют только роль, reverse (фокус), геометрию и текст — цветов не содержат; success criteria сценариев вид кнопок не описывают. Replay/compare от смены цвета не дивергирует, обновление baselines не требуется. По указанию оператора tape/GIF также не обновлялись (изменение незначительно). Наблюдение для будущего: цветовые регрессии тем в replay-конвейер принципиально не попадают — при желании можно завести задачу на опциональный цветовой слой снапшотов.

    ## Learned

    - tview Form: SetButtonBackgroundColor также меняет fg activated-стиля, SetButtonTextColor — bg activated-стиля; в styleForm оба перекрываются явным SetButtonActivatedStyle, порядок вызовов сохранён.
    - tcell.ColorDimGray = #696969 (не #555): контраст на #d0d0d0 = 3.55:1 — поэтому для light выбран #f0f0f0 (DimGray 4.82:1).
    - Порядок присвоений в catppuccinTheme важен: Button* должны ставиться ПОСЛЕ latte-переопределений Highlight/Muted, иначе кнопки получают «жёлтый на светлом» (2.31:1).
created_at: 2026-12-28T15:40:23.510926979Z
updated_at: 2026-12-29T13:59:00.444092398Z
completed_at: 2026-12-29T13:59:00.444092398Z
reopened_at: null
deleted_at: null
---

## Наблюдаемое поведение (оператор, 2026-12-28)

Фон невыбранной (нефокусной) кнопки совпадает с фоном редактируемого поля: во всех формах кнопки визуально не отличимы от полей ввода, пока не получат фокус. У выбранной (фокусной) кнопки фон отличается от фона выбранного поля — и это хорошо, такой контраст нужно сохранить.

## Причина (проверено по коду, 2026-12-28)

`styleForm` (internal/tui/presentation.go:216-227) задаёт:

- `SetFieldBackgroundColor(ContrastBackgroundColor)` — фон полей ввода (строка 222);
- `SetButtonBackgroundColor(ContrastBackgroundColor)` — фон НЕвыбранных кнопок (строка 224) — тот же цвет, что у поля;
- `SetButtonDisabledStyle(Muted на ContrastBackgroundColor)` — отключённые кнопки тоже сливаются с полями по фону (строка 226);
- `SetButtonActivatedStyle(Primitive на Highlight)` — фокусная кнопка (строка 225): фон Highlight отличается от фона сфокусированного поля (ContrastBackgroundColor) — различимо, оставить как есть.

Задача TSK-01MACYVTKP9RH7RJ201234P55F сделала кнопку читаемой (порог контраста 4.5:1 для пар «кнопка»), но не различимой по НАЗНАЧЕНИЮ: невыбранная кнопка неотличима от поля ввода по фону — при беглом взгляде Save/Cancel выглядят ещё одним полем.

## Требуемое поведение

- Фон невыбранной кнопки отличается от фона редактируемого поля (ContrastBackgroundColor). Конкретный цвет — семантический из internal/theme, согласованно для всех 7 встроенных тем (варианты: PrimitiveBackgroundColor, MoreContrastBackgroundColor, отдельный семантический цвет); решение зафиксировать в result; читаемость текста кнопки на её фоне сохраняется (порог 4.5:1).
- Активированный стиль кнопки (Highlight) не менять.
- Disabled-стиль согласовать с новым невыбранным (тоже не должен совпадать с полем).
- Единая точка правки: `styleForm` — все кнопки всех форм (entity, agent editor, settings ButtonBar, resource/group/regression/logic/UX-формы) обновляются автоматически, без локальных перекрасок.

## Проверки

- Guard-тест TestBuiltinControlContrast расширен парами «текст невыбранной кнопки / её новый фон» (и disabled-вариантом) для всех встроенных тем.
- tcell.SimulationScreen 120×40 и 80×24: в settings (ButtonBar) и форме сущности невыбранная кнопка отличается по фону от полей ввода; Tab-фокус на кнопке показывает activated-стиль; кнопки кликабельны мышью как прежде.
- По правилам AGENTS.md наблюдаемый вид форм меняется: перезаписать затронутые tape/GIF (сверить список по сценариям, показывающим формы: demo, settings, entity-lifecycle и др.), обновить затронутые UX-сценарии/baselines из свежих finished-прогонов; README/docs — если описывают вид кнопок.
- Стандартные: gofmt, go test ./..., go test -race ./..., go vet ./..., go build ., coverage ≥ 60%.

## Влияние

Среднее: во всех формах кнопки опознаются только после фокуса — замедляет работу и провоцирует ошибки («редактирую кнопку» вместо перехода к полю); данные не теряются.
