---
schema: 1
id: TSK-01MA0K35RJKNPY093QXTQBQSRK
kind: task
title: Убрать не применяемые поля из форм Edit и Move
priority: 30
parent: STO-01MA0JRT2BNFPFXQS8CMR14YQX
created_at: 2026-12-16T23:30:40.5307705Z
updated_at: 2026-12-17T14:15:44.601567467Z
completed_at: 2026-12-17T14:15:44.601567467Z
deleted_at: null
---

PLAN 6.2 формы редактирования. newEntityForm (forms.go:144-148) добавляет все поля во всех режимах, но save() (forms.go:208-218): режим Edit игнорирует выбор Parent (меняется только через Move), режим Move игнорирует kind/title/description/priority — пользователь меняет Parent в Edit-форме, сохранение молча не применяет его. Показывать в каждой форме только применимые поля или применять все введённые значения; тесты обоих режимов. Полное доказательство в дочернем баге.
