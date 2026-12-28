---
schema: 1
id: SUB-01MAXA62MVWFEP8JRV797ZW1J6
kind: subtask
title: Проверить переходы справочника и исходников
priority: 40
parent: TSK-01MAVE4F9VN5EHTJ4WE6FM33XR
result: Клавиша p теперь открывает Domain reference из sources list, read-only viewer и editor; ActionLogicReference доступен на всех трёх экранах. LogicReferenceScreen запоминает returnMode и Escape возвращает именно исходный viewer/editor, Enter по-прежнему открывает usage или активное hook-определение. TestLogicReferenceRoundTripFromViewerAndEditor проверяет оба round-trip и строку p Domain primitives в help; существующие тесты проверяют переходы Enter. docs/business-logic.md и logic.tape обновлены, tape использует ./tasking текущего дерева. logic.gif (44,0 с) перезаписан и покадрово проверен. go test/race/vet/build прошли; отдельно завершённое coverage = 84,6%. Коммит f304c32.
created_at: 2026-12-28T03:12:56.987345137Z
updated_at: 2026-12-28T03:55:19.407765577Z
completed_at: 2026-12-28T03:55:19.407765577Z
reopened_at: null
deleted_at: null
---

Укрепить SimulationScreen-тесты перехода из справочника к использованию в viewer, открытия справочника из viewer/editor и наличия горячих клавиш в общей помощи TUI.

<!-- tasking-decompose:fingerprint=72ffa9a0915a2a4327882d77e22e00ae65959e68ae53e85138a04016dc8fdf93:index=0 -->
