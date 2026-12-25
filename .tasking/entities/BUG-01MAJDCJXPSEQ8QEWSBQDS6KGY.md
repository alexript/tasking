---
schema: 1
id: BUG-01MAJDCJXPSEQ8QEWSBQDS6KGY
kind: bug
title: TUI не запускается через VHS на Windows arm64
priority: 1000
parent: TSK-01MA4VC5EJEM89M1HAYR5C29CB
result: 'Под vhs 2.0.1 на windows/arm64 ошибка не воспроизводится. Актуальный master собран в изолированный .crush/ux-agent/tasking.exe; минимальный tape инициализировал проект, запустил TUI и завершил его по q. Контактный лист кадров подтверждает отрисованное дерево и отсутствие ReadDirectoryChanges. Основной demo.gif не перезаписывался, временные файлы удалены. Гайд обновлён: native Windows рекомендован для v2, WSL оставлен fallback. Коммит c75c3c7.'
created_at: 2026-12-23T21:37:17.2385962Z
updated_at: 2026-12-25T03:45:33.5782047Z
completed_at: 2026-12-25T03:45:33.5782047Z
reopened_at: null
deleted_at: null
---

При перезаписи docs/images/demo.gif командой vhs docs/images/demo.tape на windows/arm64 бинарь, собранный из текущего master, завершается сразу после запуска: "tasking: ReadDirectoryChanges: Incorrect function." Все последующие клавиши попадают в bash, демо-проект не создаётся, GIF содержит только shell. Это блокирует обязательную перезапись демонстрации и запуск TUI в окружении VHS/ttyd. Воспроизведение: go build -o ~/bin/tasking . && vhs docs/images/demo.tape. Ошибка возникает до открытия интерфейса; go test ./... при этом проходит.

Эту задачу принимать в работу только в окружении windows/arm64. В других окружениях эту задачу игнорировать.

Обновление 2026-12-24: инструмент записи переведён на vhs v2 (`charm.land/vhs/v2`), ttyd и headless Chrome из него исключены, терминал эмулируется самим vhs. Воспроизведение и диагноз описаны для vhs 0.12.2/ttyd; под v2 баг требует перепроверки на windows/arm64, прежде чем закрывать или переформулировать. Гайд записи DOC-01MACMTC2EVX946GVP2N1EW914 обновлён соответствующе.
