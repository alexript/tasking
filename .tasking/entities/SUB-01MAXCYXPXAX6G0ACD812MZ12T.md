---
schema: 1
id: SUB-01MAXCYXPXAX6G0ACD812MZ12T
kind: subtask
title: Проверить CLI на реальном проекте
priority: 40
parent: TSK-01MAVE6453GTZ8Y6XN86XFXKPA
result: 'Добавлен TestLogicCLIRealProjectWorkflow: один собранный tasking выполняется на временном реальном проекте через init, logic list/show/validate/reload, doctor и version; проверяются layer/definition, применение внешней правки, JSON doctor, версия и статус 1 broken reload с rules.lisp/parser/reload reported в общем выводе. Тест использует реальный CLI dispatcher и процессы ОС, не внутренние вызовы runLogic*. go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84,6% при минимуме 60%. Коммит 774d77f.'
created_at: 2026-12-28T04:01:28.28529885Z
updated_at: 2026-12-28T04:14:01.764807658Z
completed_at: 2026-12-28T04:14:01.764807658Z
reopened_at: null
deleted_at: null
---

Добавить или укрепить сквозной тест собранного tasking на временном реальном проекте: init, logic list/show/validate/reload, doctor и version; проверить вывод и статусы без обхода CLI dispatcher.

<!-- tasking-decompose:fingerprint=6f6ea6d92299927c8cac9c1fa4f05824c66cc220cea127fcb460bf0209d0398a:index=0 -->
