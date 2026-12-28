---
schema: 1
id: SUB-01MAX8CP257AF2BP6QFATCXK1P
kind: subtask
title: Проверить сохранение и применение личных правил без пересборки
priority: 40
parent: TSK-01MAVE0WKSXD3BPKJMXM3ETMS4
result: 'Добавлен TestLogicEditorCtrlSAppliesPersonalRules: форма создаёт personal-файл и открывает редактор; на SimulationScreen вводится новый readinessRule, реальный Ctrl+S сохраняет его, reload применяется через UI queue, а Service.CallLogicHook сразу возвращает personal-after и статус содержит logic reloaded. Существующий тест создания проверяет содержимое hook template и обновление списка. go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84,5% при минимуме 60%. Коммит 7476e54.'
created_at: 2026-12-28T02:41:36.325971293Z
updated_at: 2026-12-28T02:47:57.848315707Z
completed_at: 2026-12-28T02:47:57.848315707Z
reopened_at: null
deleted_at: null
---

Укрепить SimulationScreen-тест создания и редактирования personal-исходника: сохранение реальным Ctrl+S, повторная загрузка слоёв через UI queue и вызов изменённого hook через общий service.

<!-- tasking-decompose:fingerprint=baad1389d9da1e684911e34dbfbcfcd52309ac2335274061bffd2d2e6694b278:index=0 -->
