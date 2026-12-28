---
schema: 1
id: SUB-01MAX6M8DYRYAG4QPDAQRGV4Q6
kind: subtask
title: Зафиксировать и проверить границы возможностей Lisp
priority: 40
parent: TSK-01MAVE2S3Z1NGZYBM762908MWM
result: 'Engine переведён на zygo.NewZlispSandbox: удалены system, файловые функции, env, exit, reflection и недетерминированные now/random. Отдельный разбор AST запрещает include в Load и Eval, сохраняя окружение пригодным после отказа. Добавлены негативные тесты примитивов, include и загруженных слоёв; тесты лимитов фиксируют типы Kind и устойчивые фрагменты сообщений. go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84,5% при минимуме 60%. Коммит 033c037.'
created_at: 2026-12-28T02:10:47.358268633Z
updated_at: 2026-12-28T02:22:17.040392342Z
completed_at: 2026-12-28T02:22:17.040392342Z
reopened_at: null
deleted_at: null
---

Проверить фактический набор встроенных и доменных примитивов zygomys, отсутствие доступа к ФС, сети, процессам и незадекларированной недетерминированности; добавить негативные тесты исполнения слоёв и тесты контракта ошибок лимитов.

<!-- tasking-decompose:fingerprint=368eea0e5c99f5dc837ebd7cfedce341ec3a5d60c3dbb2b1e19ff9473c8e9c6a:index=0 -->
