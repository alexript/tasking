---
schema: 1
id: SUB-01MANKV8FWRNB26JAWJ38D24V4
kind: subtask
title: Документировать группировку и выполнить проверки
priority: 890
parent: TSK-01MA4X8HHZ9Z4S7SBX284ZD5K7
depends_on:
    - SUB-01MANKV8FW3XE0WAVDQ14ZN8YY
result: Пользовательская документация дополнена группировкой в features и точными XDG-путями groups/groups/<GRP-ID>.json и groups/memberships/<SHA-256-project-root>.json в configuration. Create/rename, assign/move/Ungrouped, delete/restore и keyboard/mouse workflow уже полностью описаны в keyboard-controls.md; явно указано отсутствие записей в проекте и Git commits. go test ./..., go vet ./... и go build . прошли; coverage 83.7%, check-coverage прошёл. go test -race недоступен на windows/arm64. Коммит 2d2ec7e.
created_at: 2026-12-25T03:27:52.8285013Z
updated_at: 2026-12-25T03:41:37.1271818Z
completed_at: 2026-12-25T03:41:37.1271818Z
reopened_at: null
deleted_at: null
---

Документировать create/rename/delete/restore, перемещения и Ungrouped с точным XDG-путём; выполнить стандартные проверки и coverage.

<!-- tasking-decompose:fingerprint=fc890770233e3a426c40d9ba083e8e53e5e4c8b4e2d73cb85c3c08b791d7169c:index=1 -->
