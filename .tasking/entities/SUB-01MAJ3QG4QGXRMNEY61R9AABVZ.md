---
schema: 1
id: SUB-01MAJ3QG4QGXRMNEY61R9AABVZ
kind: subtask
title: Обновить демонстрацию управления группами
priority: 520
parent: TSK-01MA4X7JNQ3S7AJTRQ5GYBHJNM
depends_on:
    - SUB-01MAJ3QG4QYXYSSNE8E67V641V
result: 'Выполнено коммитом c1855e0 (`docs: demonstrate epic group management`). `docs/demo.tape` дополнен сценарием G create Research, R rename Delivery, Delete confirm, T deleted list и r restore. `docs/demo.gif` перезаписан через vhs с Linux ARM64 binary в WSL и последующим восстановлением Windows binary. ffprobe: 27.48s, 2485558 bytes. Кадры проверены: Create group, Research/Delivery в дереве, удаление, Deleted groups, Group restored, последующие UX resources и Settings. README.md:5 ссылается на обновлённый файл. `git diff --check` зелёный.'
created_at: 2026-12-23T18:48:29.07932Z
updated_at: 2026-12-23T19:22:42.5317916Z
completed_at: 2026-12-23T19:22:42.5317916Z
reopened_at: null
deleted_at: null
---

Актуализировать docs/demo.tape для новых диалогов групп, перезаписать docs/demo.gif через vhs и проверить кадры, длительность и README-ссылку. Учесть Windows/WSL способ записи из BUG-01MAJ1TWQYNRWDKSMZDQWX7XWM.

<!-- tasking-decompose:fingerprint=b9fc49359838905688f8928dd7b2fa477695beb9d4410c3bde56f91729048300:index=2 -->
