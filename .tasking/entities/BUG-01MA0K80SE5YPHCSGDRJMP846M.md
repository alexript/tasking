---
schema: 1
id: BUG-01MA0K80SE5YPHCSGDRJMP846M
kind: bug
title: Буквы a и r не вводятся в fuzzy-поле редактора зависимостей
priority: 10
parent: TSK-01MA0K2F35QVQE5PP7W7XPPS6M
created_at: 2026-12-16T23:33:19.2783119Z
updated_at: 2026-12-17T07:34:55.676428847Z
completed_at: 2026-12-17T07:34:55.676428847Z
deleted_at: null
---

tui/dependencies.go:58-72 SetInputCapture контейнера перехватывает KeyRune 'a' и 'r' до обработчика сфокусированного поля (tview box.go:161-170 WrapInputHandler выполняет capture родителя раньше flex.go:250-261); фокус в Search (dependencies.go:77). Ввод «rear» даёт: r→Remove, e,a→в поле, r→Remove — поиск невозможен.
