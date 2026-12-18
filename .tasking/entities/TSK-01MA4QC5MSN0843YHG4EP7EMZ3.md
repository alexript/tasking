---
schema: 1
id: TSK-01MA4QC5MSN0843YHG4EP7EMZ3
kind: task
title: Сценарий ошибки и переподключения агента
priority: 700
parent: STO-01MA4Q5N7Z7AXSJDA16RV0H83M
created_at: 2026-12-18T14:02:27.353605681Z
updated_at: 2026-12-18T15:23:09.74888285Z
completed_at: null
deleted_at: null
---

Добавить `agent-reconnect`: тестовый агент завершается или возвращает ошибку во время startup/prompt; UI показывает понятный сбой и прекращает spinner. Ctrl-R переподключается с тем же entity/project context, восстанавливает ввод и не дублирует процессы; Esc остаётся доступным в ошибочном состоянии.
