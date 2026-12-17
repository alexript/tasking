---
schema: 1
id: BUG-01MA0K8AR9FVT579P7NPBXZHZX
kind: bug
title: Формы Edit и Move показывают поля, которые не применяются
priority: 30
parent: TSK-01MA0K35RJKNPY093QXTQBQSRK
created_at: 2026-12-16T23:33:29.4815491Z
updated_at: 2026-12-17T10:06:59.172209201Z
completed_at: 2026-12-17T10:06:59.172209201Z
deleted_at: null
---

forms.go:144-148 newEntityForm добавляет все поля во всех режимах; save() (forms.go:208-218) в режиме Edit игнорирует Parent, в режиме Move игнорирует kind/title/description/priority. Пользователь меняет Parent в Edit — молча не применяется.
