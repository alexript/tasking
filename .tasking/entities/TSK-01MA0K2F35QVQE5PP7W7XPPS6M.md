---
schema: 1
id: TSK-01MA0K2F35QVQE5PP7W7XPPS6M
kind: task
title: Исправить перехват клавиш a/r в редакторе зависимостей
priority: 10
parent: STO-01MA0JRT2BNFPFXQS8CMR14YQX
created_at: 2026-12-16T23:30:17.3178908Z
updated_at: 2026-12-29T19:22:03.9576418Z
completed_at: 2026-12-29T19:22:03.9576418Z
reopened_at: 2026-12-28T15:37:55.239256642Z
deleted_at: null
---

В редакторе зависимостей (tui/dependencies.go:58-72) input capture контейнера перехватывает буквы a и r ДО обработчика сфокусированного fuzzy-поля: capture родителя в tview выполняется раньше (box.go WrapInputHandler, flex.go), фокус по умолчанию в поле Search (dependencies.go:77). Набрать «rear», «draft» и т.п. в fuzzy-поиске зависимостей невозможно — буквы потребляются и запускают Add/Remove. Исправить проверкой фокуса в capture (образец — navigation.go:46) или переносом привязки на списки; тест с вводом слова, содержащего a и r. Полное доказательство в дочернем баге.
