---
schema: 1
id: BUG-01MA0K8Y164YCD6QQRZXAT60YZ
kind: bug
title: --root после подкоманды молча игнорируется
priority: 25
parent: TSK-01MA0K4HSMWTWKP39ZGN3R6MZM
created_at: 2026-12-16T23:33:49.2223336Z
updated_at: 2026-12-17T08:28:49.461008093Z
completed_at: 2026-12-17T08:28:49.461008093Z
deleted_at: null
---

main.go:37-47 flag.Parse до подкоманды: tasking init --root X → root пуст, --root X в NArg() отброшен; init выполняется в автоопределённом корне. Эмпирически: tasking unknown --root Z:/no_such_dir → «project root not found from <cwd>» (флаг проигнорирован); tasking --root Z:/no_such_dir unknown → флаг учтён. README документирует только порядок «--root перед командой» (README.md:51-57).
