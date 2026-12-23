---
schema: 1
id: SUB-01MAJ0EH9SQ1WJ1QGHWF92P9T2
kind: subtask
title: Обновить демонстрацию дерева без корневого узла
priority: 20
parent: TSK-01MAHP5J6ZQZT1V2TA7EPGXQ3V
depends_on:
    - SUB-01MAJ0EH9S2YKP502777XPV3KW
result: '`docs/demo.gif` перезаписан текущим интерфейсом и зафиксирован коммитом 24cf55f (`docs: refresh demo without project root`). `docs/demo.tape` остался актуальным без изменений; README.md:5 продолжает ссылаться на `docs/demo.gif`. ffprobe: 22.76s, 2088553 bytes. Извлечённые кадры проверены: основное дерево начинается с `Ungrouped`, затем epic/story/task, отдельного проектного корня нет; Search и Settings также записаны. Две неудачные записи из-за смешения Windows binary и WSL shell восстановлены из HEAD; проблема и рабочий способ записи Linux ARM64 binary задокументированы в BUG-01MAJ1TWQYNRWDKSMZDQWX7XWM.'
created_at: 2026-12-23T17:51:09.6255488Z
updated_at: 2026-12-23T18:31:20.8712543Z
completed_at: 2026-12-23T18:31:20.8712543Z
reopened_at: null
deleted_at: null
---

После изменения дерева обновить затронутые docs/*.tape, перезаписать docs/demo.gif через vhs согласно DOC-01MACMTC2EVX946GVP2N1EW914, проверить запись и ссылку в README.md.

<!-- tasking-decompose:fingerprint=71595006e3471c612d23b4fcc71aa3f11a416c337191316964cbc422b537151d:index=1 -->
