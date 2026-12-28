---
schema: 1
id: SUB-01MAXCYXPXAX6G0ACD82F1R49M
kind: subtask
title: Синхронизировать README и docs по CLI
priority: 30
parent: TSK-01MAVE6453GTZ8Y6XN86XFXKPA
depends_on:
    - SUB-01MAXCYXPXAX6G0ACD812MZ12T
result: 'README теперь явно связывает Quick start с CLI; quick-start содержит рабочие примеры logic list/show/validate/reload с правильным положением --root и ссылку на главу бизнес-логики. docs/business-logic.md исправлен по фактическому диалекту: комментарии // и /* */, точка с запятой не является комментарием, что согласовано с development.md и исполнением. Реальные ./tasking logic validate --root . и ./tasking logic show --root . readinessRule прошли; go test/race/vet/build и coverage 84,6% прошли. Коммит 83c3f39.'
created_at: 2026-12-28T04:01:28.28529885Z
updated_at: 2026-12-28T04:20:10.787423939Z
completed_at: 2026-12-28T04:20:10.787423939Z
reopened_at: null
deleted_at: null
---

Сверить команды и примеры с фактическим CLI, обновить минимальный README и соответствующие главы quick-start/business-logic, включая logic reload; выполнить стандартные проверки и покрытие.

<!-- tasking-decompose:fingerprint=6f6ea6d92299927c8cac9c1fa4f05824c66cc220cea127fcb460bf0209d0398a:index=1 -->
