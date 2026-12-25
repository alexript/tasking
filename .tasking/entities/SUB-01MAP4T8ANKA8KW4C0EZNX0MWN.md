---
schema: 1
id: SUB-01MAP4T8ANKA8KW4C0EZNX0MWN
kind: subtask
title: Выделить базовый каркас resourceFormBase для форм UX-ресурсов
priority: 10
parent: TSK-01MAP1PZSKWET1CXT1282XTGNW
result: 'Создан internal/tui/resource_form.go с базовым каркасом resourceFormBase: Form + row-Flex с рамкой и стилем, addSaveCancelButtons (Save/Cancel с iconText, выравниванием по центру, ошибки save через setError), setTitle через symbolTitle, show (AddAndSwitchToPage + фокус), closeToMain (возврат к main tree). readonlyInput перенесён из persona_form.go в базу. Поведение форм не изменено. Проверки: gofmt, go vet, go build, go test ./... — всё зелёное. Коммит: 4cdcf55 refactor(tui): add shared resourceFormBase skeleton for UX resource forms'
created_at: 2026-12-25T08:24:25.685457962Z
updated_at: 2026-12-25T08:28:03.579583816Z
completed_at: 2026-12-25T08:28:03.579583816Z
reopened_at: null
deleted_at: null
---

## Что сделать

Создать internal/tui/resource_form.go с неэкспортируемым базовым каркасом для TUI-форм UX-ресурсов:

- Структура resourceFormBase: tview.Form + tview.Flex, кнопки Save/Cancel с выравниванием и стилем (iconText, styleForm, SetButtonsAlign).
- readonlyInput (перенести из persona_form.go, где он сейчас живёт).
- Общие helpers: установка заголовка через app.symbolTitle, регистрация страницы в Pages, возврат фокуса (ux-resources browser или main tree).
- Поведение Esc/Cancel и порядок фокуса должны сохраняться.

## Проверки

gofmt, go test ./..., go vet ./..., go build . — после этого шага поведение форм ещё не меняется, каркас только появляется.
