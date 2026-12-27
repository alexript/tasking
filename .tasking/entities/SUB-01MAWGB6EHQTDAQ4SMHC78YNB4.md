---
schema: 1
id: SUB-01MAWGB6EHQTDAQ4SMHC78YNB4
kind: subtask
title: Переход к строке в редакторе
priority: 30
parent: TSK-01MAVE67ZTFPP6HK6GZYV6P18V
depends_on:
    - SUB-01MAWGB6EHQTDAQ4SMHASF7B09
result: 'Добавлен Ctrl+G в редакторе: форма перехода к строке с локализованными заголовком/кнопками/ошибкой и mode.logic-goto. Номер проверяется как целое в диапазоне 1…N (пустой буфер допускает 1); Enter переходит, Esc отменяет без движения курсора. Добавлены SimulationScreen-тесты invalid/valid/Esc, обновлены docs и logic.tape с go-to-line. Коммит eefe1ad (`feat(tui): add go-to-line for logic editor`). Полные go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84.5%.'
created_at: 2026-12-27T19:41:21.745575769Z
updated_at: 2026-12-27T23:33:45.962848974Z
completed_at: 2026-12-27T23:33:45.962848974Z
reopened_at: null
deleted_at: null
---

Добавить переход к указанной строке буфера, обработку некорректного ввода, горячие клавиши/справку и тесты.

<!-- tasking-decompose:fingerprint=413287b2b17f5104d124f5518342806780edf284fbc4ead5cf1c2886ee5f63c7:index=1 -->
