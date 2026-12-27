---
schema: 1
id: TSK-01MAVE75GNXQD2WH9VGZFW7KE2
kind: task
title: Сохранение с минимальными Git-диффами
priority: 20
parent: STO-01MARJC9CZNN10W20SC3XXQN35
depends_on:
    - TSK-01MAVE754N3M3V7VACQCWMD6N9
result: 'Подтверждено и покрыто сквозным регрессионным тестом: Ctrl+S передаёт текст редактора в SaveLogicSource без переформатирования, сохраняет LF, trailing spaces и отсутствие финального newline; запись идёт через storage.WriteFileAtomic (temp + fsync + rename + fsync каталога), временные файлы удаляются. Коммит cd592a0 (`test(tui): verify exact logic source saves`). Проверки: go test ./..., go vet ./..., go build ., покрытие 84.6% и сфокусированный race-тест прошли. Общий go test -race ./... выявил не связанную с сохранением гонку App.rememberSelection, зарегистрирован BUG-01MAWH1E8DKQCK2FXBFHNKTWVN.'
created_at: 2026-12-27T09:44:58.133942076Z
updated_at: 2026-12-27T19:54:12.111448513Z
completed_at: 2026-12-27T19:54:12.111448513Z
reopened_at: null
deleted_at: null
---

Сохранение пишет файл в том виде, как он в редакторе (LF, без переформатирования), чтобы Git-диффы оставались минимальными; проектные файлы пригодны для версионирования; атомарная запись temp+rename+fsync. Часть истории STO-01MARJC9CZNN10W20SC3XXQN35.
