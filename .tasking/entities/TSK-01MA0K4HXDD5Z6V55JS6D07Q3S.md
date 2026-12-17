---
schema: 1
id: TSK-01MA0K4HXDD5Z6V55JS6D07Q3S
kind: task
title: Валидировать команды и позиционные аргументы до resolveRoot
priority: 20
parent: STO-01MA0JS53GWEX2ZHKZ7FCWYAJM
created_at: 2026-12-16T23:31:25.7416853Z
updated_at: 2026-12-17T14:15:44.601567467Z
completed_at: 2026-12-17T14:15:44.601567467Z
deleted_at: null
---

cmd/tasking/main.go:44-47 берёт command=Arg(0) без проверки лишних позиционных аргументов, resolveRoot (52-55) выполняется до switch: tasking typo в каталоге без проекта выдаёт «project root not found; run 'tasking init'» вместо «unknown command», tasking init лишний_аргумент молча игнорирует лишнее. Валидировать команду и аргументы до resolveRoot; тесты на неизвестную команду и лишние аргументы. Полное доказательство в дочернем баге.
