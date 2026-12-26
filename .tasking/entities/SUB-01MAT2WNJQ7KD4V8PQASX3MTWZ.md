---
schema: 1
id: SUB-01MAT2WNJQ7KD4V8PQASX3MTWZ
kind: subtask
title: Документация control_id-поведения реплея в AGENTS.md
priority: 40
parent: TSK-01MAT2VPJ8SN8QMDW0S49K39GM
depends_on:
    - SUB-01MAT2WN9YVKW6BJ8C03R5CNQW
created_at: 2026-12-26T21:07:45.367307504Z
updated_at: 2026-12-26T21:08:03.378319168Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Что сделать

Задокументировать в AGENTS.md (раздел про UX baselines) поведение: записанные клики хранят control_id с координатным fallback, реплей разрешает control_id по текущему layout; старые отчёты с координатными кликами по-прежнему реплятся по координатам. При необходимости обновить docs/mcp-server.md (tasking_ux_action/replay).

## Проверки

gofmt не требуется (md); go test ./... — зелёное.
