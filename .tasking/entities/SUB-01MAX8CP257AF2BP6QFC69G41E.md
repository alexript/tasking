---
schema: 1
id: SUB-01MAX8CP257AF2BP6QFC69G41E
kind: subtask
title: Проверить диагностику ошибок парсинга редактора
priority: 30
parent: TSK-01MAVE0WKSXD3BPKJMXM3ETMS4
depends_on:
    - SUB-01MAX8CP257AF2BP6QFATCXK1P
result: 'TestLogicEditorSaveRejectsParseErrorAndRecovers на SimulationScreen проверяет реальный Ctrl+S: broken personal source не перезаписывает original на диске, dirty buffer сохраняется, статус содержит personal/mine.lisp/__main:0/parser needs more input. После исправления повторный Ctrl+S записывает точный текст, очищает dirty, reload проходит UI queue и Service.CallLogicHook возвращает recovered. go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84,5% при минимуме 60%. Коммит e214638.'
created_at: 2026-12-28T02:41:36.325971293Z
updated_at: 2026-12-28T02:54:13.664231148Z
completed_at: 2026-12-28T02:54:13.664231148Z
reopened_at: null
deleted_at: null
---

Укрепить SimulationScreen-тест: ошибочный personal-исходник при Ctrl+S не перезаписывает файл, сохраняет dirty buffer и показывает слой, файл, позицию и причину; после исправления сохранение и reload успешны. Выполнить стандартные проверки и покрытие.

<!-- tasking-decompose:fingerprint=baad1389d9da1e684911e34dbfbcfcd52309ac2335274061bffd2d2e6694b278:index=1 -->
