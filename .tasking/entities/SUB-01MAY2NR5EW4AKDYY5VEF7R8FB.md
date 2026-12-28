---
schema: 1
id: SUB-01MAY2NR5EW4AKDYY5VEF7R8FB
kind: subtask
title: Подсказки, справка и документация вкладок
priority: 30
parent: TSK-01MAXX5N3QRJWDNWE3D2V6KHA2
depends_on:
    - SUB-01MAY2NR5EW4AKDYY5VBP9JPX4
result: 'Добавлены подсказки Tab/Backtab для переключения буферов редактора логики: ScreenBinding, контекстные Hints, Help и footer, локализованные сообщения во всех 9 локалях. Обновлены docs/business-logic.md, docs/keyboard-controls.md, docs/images/logic.tape и перезаписанный docs/images/logic.gif; запись визуально проверена. Добавлен TestLogicBufferSwitchingAppearsInHintsHelpAndEditorFooter. Проверки пройдены: localetl validate, go test ./..., go test -race ./..., go vet ./..., go build ., общее покрытие 84.7% при минимуме 60%. Коммит: 18cf1b4 (feat(tui): advertise logic buffer switching).'
created_at: 2026-12-28T10:20:56.366261175Z
updated_at: 2026-12-28T12:37:40.729145064Z
completed_at: 2026-12-28T12:37:40.729145064Z
reopened_at: null
deleted_at: null
---

Зарегистрировать Tab/Backtab в ScreenBindings для logic-file/editor, согласовать локальные Footer и Help; добавить локализацию через localetl для 9 локалей, обновить docs/keyboard-controls.md и затронутые tape/GIF, обновить только существующие затронутые UX baselines из fresh finished runs.

<!-- tasking-decompose:fingerprint=58376e66e3a0f795398de24cbaf1a0e66b965aaf0dc741878e684921fef81325:index=1 -->
