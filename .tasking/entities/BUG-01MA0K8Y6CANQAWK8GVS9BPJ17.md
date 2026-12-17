---
schema: 1
id: BUG-01MA0K8Y6CANQAWK8GVS9BPJ17
kind: bug
title: Неизвестная команда проверяется после resolveRoot, лишние аргументы игнорируются
priority: 20
parent: TSK-01MA0K4HXDD5Z6V55JS6D07Q3S
created_at: 2026-12-16T23:33:49.3888396Z
updated_at: 2026-12-17T07:57:30.130366115Z
completed_at: 2026-12-17T07:57:30.130366115Z
deleted_at: null
---

main.go:44-47 command=Arg(0), NArg не проверяется; resolveRoot (52-55) до switch (83-84 default). tasking typo вне проекта → «project root not found; run 'tasking init'» вместо «unknown command»; tasking init лишний_аргумент → лишнее молча игнорируется. Эмпирически подтверждено собранным бинарником.
