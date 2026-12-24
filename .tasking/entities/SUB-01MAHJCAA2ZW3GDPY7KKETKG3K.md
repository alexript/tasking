---
schema: 1
id: SUB-01MAHJCAA2ZW3GDPY7KKETKG3K
kind: subtask
title: История запусков в просмотрщике плана
priority: 520
parent: TSK-01MA4VC5HDY620P37AFHQEPF4Y
depends_on:
    - SUB-01MAHJCAA2ABXX1HTQ1C1DZETN
result: 'Реализовано, коммит 0fccc69. Просмотрщик плана показывает историю запусков: исход последнего запуска, затем раздел «История запусков» с датой, overall status и counts каждого RRN (новые сверху). Клавиша h открывает экран истории (таблица: дата, статус, pass/fail/blocked/skipped/not run, новые сверху, статусы окрашены семантическими цветами), Enter раскрывает хранимый запуск: started/finished, plan digest на момент записи, результаты (кейс → статус → заметка, названия кейсов из текущего плана с fallback на ID) и итоговый Markdown summary; Esc возвращает к истории, затем к просмотрщику. История доступна и для удалённого плана (только чтение); append-only подтверждён тестом: повторный запуск через TUI создаёт вторую запись, первая не изменяется. Watcher обновляет открытую историю при внешних записях запусков; закрытие viewer/браузера убирает страницы истории. Добавлены 13 ключей во все 9 локалей через localetl (validate OK), обновлены подсказки viewer''а. README, docs/demo.tape и demo.gif перезаписаны (vhs v2, 99.32s, кадры и файлы демо-проекта проверены). Тесты SimulationScreen: история/детали/цвета/подсказки, append-only, пустая история, удалённый план. go test ./..., go test -race (tui, service), go vet ./..., go build ., coverage 83.6% — успешно.'
created_at: 2026-12-23T13:45:16.866627333Z
updated_at: 2026-12-24T12:22:14.354499029Z
completed_at: 2026-12-24T12:22:14.354499029Z
reopened_at: null
deleted_at: null
---

В просмотрщике плана показать историю RRN: даты, counts и overall status по каждому запуску; открытие run раскрывает исходный plan digest, результаты (case → статус → заметка) и summary. Повторный запуск после существующих создаёт новую запись, прежние записи не изменяются (append-only). Тесты SimulationScreen.

<!-- tasking-decompose:fingerprint=5c41c3ec279f272410e8e5e5befc7ad2943af8a5512baf1bc75d51746322f87a:index=2 -->
