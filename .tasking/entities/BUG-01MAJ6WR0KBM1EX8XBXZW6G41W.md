---
schema: 1
id: BUG-01MAJ6WR0KBM1EX8XBXZW6G41W
kind: bug
title: Демо назначения групп наследует XDG и не подтверждает DropDown
priority: 510
parent: TSK-01MA4X7JVPYT7RKY4EKW0HY91G
created_at: 2026-12-23T19:43:46.7073214Z
updated_at: 2026-12-23T19:43:46.7073214Z
completed_at: null
reopened_at: null
deleted_at: null
---

При проверке кадров обновлённого `docs/demo.gif` обнаружено: дерево содержит `Delivery · 0` и `Research · 0`, эпик остаётся Ungrouped.

Причины:
1. `docs/demo.tape` сбрасывает только `/tmp/tasking-demo`, но использует глобальный XDG state. Группы прошлых VHS-записей сохраняются между прогонами; rename Delivery конфликтует с прежней группой, поэтому кадр показывает две пустые группы.
2. Последовательность `Down Down Tab Tab Enter` не подтверждает выбор DropDown. В `tview.DropDown.InputHandler` Tab лишь закрывает список; currentOption обновляется через Enter во вложенном List. Поэтому форма закрывается с исходным Ungrouped и не вызывает MoveEpic.

Исправление: задать в tape изолированные `XDG_STATE_HOME`, `XDG_CONFIG_HOME`, `XDG_CONFIG_DIRS` и очищать их при подготовке; назначение выполнять `Down Enter Tab Enter`, возврат — `Up Enter Tab Enter`. После перезаписи проверить кадр `Delivery · 1` с Tasking внутри группы и последующий возврат в Ungrouped.
