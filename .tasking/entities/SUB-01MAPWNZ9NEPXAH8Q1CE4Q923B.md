---
schema: 1
id: SUB-01MAPWNZ9NEPXAH8Q1CE4Q923B
kind: subtask
title: 'Тесты SimulationScreen: визуальная различимость полей и фокус'
priority: 20
parent: TSK-01MAPR05HCX0CKBRJKKQJGDSSQ
depends_on:
    - SUB-01MAPWNQV16M108VSXCGDK8MVW
result: 'Тесты добавлены (internal/tui/focused_form_test.go) и сразу выявили реальный дефект родительской реализации: для полей с ограниченной шириной (например, Priority, SetFieldWidth(20)) лента подсветки обрывалась после поля — внутренний Box элемента заливал весь rect своим фоном (ColorDefault), стирая бэнд. Исправлено в internal/tui/focused_form.go: бэнд красит всю строку inner-rect, а фон Box каждого элемента (InputField/TextArea/DropDown/Checkbox) выставляется в цвет бэнда перед отрисовкой. Тесты: TestFormFieldBandsDistinguishFieldsAndFollowFocus (entity-form create: фон строк=ContrastBackgroundColor, цвет подписи Highlight у сфокусированного и Muted у остальных, Tab/Backtab по всем полям) и TestFormFieldBandsConsistentAcrossDialogs (settings и search), оба на 120×40 и 80×24. Проверки: go test ./..., go vet ./..., go build . зелёные. Изменение видимой отрисовки затрагивает UX baselines — это отслеживается в SUB-01MAPWP73QNWNBDGC40P1ZQWK2.'
created_at: 2026-12-25T15:21:31.189351892Z
updated_at: 2026-12-25T19:29:35.831122324Z
completed_at: 2026-12-25T19:29:35.831122324Z
reopened_at: null
deleted_at: null
---

## Что сделать

Добавить/обновить тесты на tcell.SimulationScreen (120×40 и 80×24) для диалогов с формами:

- Поля визуально различимы между собой (подсветка строки сфокусированного поля/стили подписей из родительской задачи SUB-01MAPWNQV16M108VSXCGDK8MVW).
- Tab/Backtab переключают фокус, подсветка следует за фокусом.
- Вид согласован между диалогами (settings, entity-form и др.).

## Проверки

go test ./... зелёный; тесты проходят под -race.

## Критерий готовности

Тесты фиксируют визуальную различимость полей и поведение фокуса; зависит от SUB-01MAPWNQV16M108VSXCGDK8MVW.
