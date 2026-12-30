---
schema: 1
id: TSK-01MAXWHYK20ANBQYV72D6H8TVZ
kind: task
title: 'Анализ контраста тем оформления: яркость фона близка к яркости текста'
priority: 40
parent: STO-01MA01WBBSR8NP2KKPSRG7X5X3
related_to:
    - TSK-01MAXYQKF9SZD19RGG8MFC4V7S
created_at: 2026-12-28T08:34:00.418395793Z
updated_at: 2026-12-30T21:17:02.522162721Z
completed_at: 2026-12-30T21:17:02.522162721Z
reopened_at: null
deleted_at: null
---

## Текущее поведение

В темах оформления часть семантических цветов текста по контрасту не читается на своём фоне. Замер по фактическим значениям internal/theme/theme.go через tcell (WCAG 2.1, относительная яркость, 2026-12-28; порог 4.5:1 как в TestBuiltinControlContrast из TSK-01MACYVTKP9RH7RJ201234P55F):

- TertiaryTextColor на PrimitiveBackground ниже порога во всех 7 темах: latte 2.83 (Overlay1 #8c8fa1 на Base), frappe 3.65, macchiato 4.14, mocha 4.44 (AA-large), default/dark 4.09 (tview-дефолт зелёный #008000), light 5.14 (проходит, но стоит перепроверить в матрице).
- InverseTextColor на ContrastBackground провален во всех темах: latte 1.37 (Base на Surface0), frappe 1.30, macchiato 1.31, mocha 1.30, dark 2.44, default/light 1.00 (текст на фоне того же цвета). Нужно проверить фактические места рисования InverseText (tview использует его для инвертированных участков) — провал подтверждается только там, где пара реально встречается.
- latte Accent (переопределён Blue #1e66f5) на Base — 4.34, ниже порога 4.5; Accent рисуется текстом: ready-состояние и epic-вид в дереве (theme.go StateColor/KindColor), сфокусированные подписи, ключевые слова/функции lisp-подсветки.
- Контекст: TSK-01MACYVTKP9RH7RJ201234P55F уже закрыл пары контролов (label, display/focus/editing поля, selector/options, checkbox, кнопки, выделение дерева, status, error) юнит-тестом с порогом 4.5:1 — TestBuiltinControlContrast. Эта задача покидает непокрытое: цвета ДАННЫХ (State/Kind в дереве, подсказки форм, lisp-подсветка, Muted/Accent вне контрольных пар), TertiaryTextColor, InverseTextColor и пользовательские темы.
- Проверка контраста при загрузке пользовательских тем (internal/theme/load.go) отсутствует — битая пользовательская тема принимается молча.

## Цель

- Построить фактическую матрицу использования цветов: какие семантические цвета рисуются как текст на каких фонах в реальных виджетах (дерево и State/Kind цвета, подсказки форм, статусная строка, lisp-подсветка internal/tui/lisp_highlight.go, экраны regressions/UX, selected-состояния, Inverse-рисование) — включая пары, не вошедшие в TestBuiltinControlContrast.
- Замерить контраст каждой используемой пары для всех 7 встроенных тем и загружаемых пользовательских тем; порог 4.5:1 (с обоснованием исключений для декоративного текста, если появятся).
- Отчёт: пары «тема × цвета × контраст × где встречается × предложенное значение», приложить к задаче (result или связанный документ).
- Исправить значения встроенных тем по отчёту (например, TertiaryTextColor во всех темах; latte Accent — более контрастный оттенок из палитры); расширить guard-тест (по образу TestBuiltinControlContrast) на полную матрицу данных-текста; решение о валидации пользовательских тем (диагностика при загрузке с именем темы и парой) зафиксировать в плане.
- Документация: docs/configuration.md — правила контраста для авторов кастомных тем.

## Ограничения

- Коррекции минимальны, направлены на читаемость, характер тем сохраняется (не «перекрашивать Catppuccin по вкусу»); значения брать из той же палитры (Subtext/Overlay/Surface), а не произвольно.
- Изменения только в internal/theme и выбор цветов в TUI, если причина в использовании; семантика tview/tcell не меняется.
- Пары, уже покрытые TestBuiltinControlContrast, не дублировать — расширять тот же тест.
- Изменение наблюдаемого вида затрагивает правила AGENTS.md: обновить затронутые *.tape/GIF и UX-сценарии/baselines (сценарии со сменой тем — change-theme), базовые снимки в default-теме — только если default меняется.

## Порядок работ

При взятии в работу декомпозировать: (1) матрица использования и замер; (2) отчёт и согласование исправлений; (3) правка значений и расширение guard-теста; (4) валидация пользовательских тем; (5) docs, demo GIF, baselines — с приоритетами и зависимостями.

## Критерий готовности

Вся фактическая матрица «текст-на-фоне» встроенных тем проходит порог (расширенный автотест фиксирует); пользовательские темы с контрастными провалами диагностируются при загрузке; отчёт приложен; docs/configuration.md описывает правила; стандартные test/race/vet/build/coverage проходят.

## Приложенный отчёт и согласованные решения (шаги 1–2 декомпозиции)

- Полный отчёт «тема × пара × контраст × где встречается × предложенное значение» и решения приложены связанным документом **`DOC-01MB3DCTYJCRZX8CSJFS0H71P2`** («Отчёт контраста тем оформления: матрица, предложенные значения и решения») и сохранены в result подзадачи `SUB-01MB3CJDB1NKZ7B04TK4GC2E25`.
- Палитровые правки (`theme.go`): TertiaryTextColor default/dark → `tcell.ColorGray` (в `Default()`, dark наследует), light явно `tcell.ColorGreen`, latte → `flavor.Subtext1()`, frappe/macchiato/mocha → `flavor.Overlay2()`; latte `Accent` и `GraphicsColor` → `flavor.Mauve()`; light `GraphicsColor` → `tcell.ColorTeal`. `InverseTextColor` не менять (реальная пара — InverseText on PrimaryText — проходит везде 7.06–21.00; гипотеза Inverse on ContrastBg опровергнута фактическим сайтом `button.go:45`).
- Правки выбора цвета в TUI (палитрой не решаются): `tree.go` для выбранного узла ставит fixed-колонкам и строке и fg, и bg из `selectedTextStyle`; `Cases` selected text fg → `PrimitiveBackgroundColor` (в `regression_plan_form.go` и `presentation.go`); `lisp_highlight.go` не перекрашивает fg ячеек с фоном выделения (сохраняется `PrimitiveBg on PrimaryText`).
- Guard-тест расширяется тем же `TestBuiltinControlContrast` семью genuinely-new строками (`text/plain`, `text/secondary`, `accent/data`, `graphics/kind`, `tertiary/text`, `selection/row`, `button/standalone-focus`), без удаления старых 15 строк; все 16 целевых фактических пар проверены — проходят >= 4.5 во всех 7 темах после этих правок.
- Пользовательские темы с контрастными провалами отклоняются ошибкой в `loadFile` (`loadFile`/`LoadCustom`): сообщение содержит имя темы, список всех проваленных фактических пар (16 общих пар, дедуп по hex), hex fg/bg и ratio. На старте срабатывает существующий fallback на `Builtins()` с выводом `themeErr` через `app.setError`. Набор исходных фикстур тестов/сценария `change-theme` (Ocean) приведены в отчёте к контрастным значениям — обновить в шаге валидации.
- Вынесено отдельно с численным обоснованием: Markdown CodeBlock сторонние токены chroma — задача `TSK-01MB3DB2MMGMFF3MG7J1CSBEK7`; перезапись Error-цвета label фокусной формой — баг `BUG-01MB3DB33C4KEH5KZ387SZVBZQ`.
