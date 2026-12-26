---
schema: 1
id: SUB-01MAT2WNJQ7KD4V8PQASX3MTWZ
kind: subtask
title: Документация control_id-поведения реплея в AGENTS.md
priority: 40
parent: TSK-01MAT2VPJ8SN8QMDW0S49K39GM
depends_on:
    - SUB-01MAT2WN9YVKW6BJ8C03R5CNQW
result: 'AGENTS.md (раздел UX baselines): задокументировано, что записанные клики хранят control_id (хит-тест по координатам против before-снимка) вместе с координатами, реплей привязывает клик к текущей позиции контрола и падает на координаты при неразрешимом control_id; отчёты до изменения реплятся по координатам как раньше. docs/mcp-server.md: в описание tasking_ux_action добавлена семантика control_id/x/y клика. go test ./..., go vet ./..., go build . — зелёные.'
created_at: 2026-12-26T21:07:45.367307504Z
updated_at: 2026-12-26T21:16:35.063138161Z
completed_at: 2026-12-26T21:16:35.063138161Z
reopened_at: null
deleted_at: null
---

## Что сделать

Задокументировать в AGENTS.md (раздел про UX baselines) поведение: записанные клики хранят control_id с координатным fallback, реплей разрешает control_id по текущему layout; старые отчёты с координатными кликами по-прежнему реплятся по координатам. При необходимости обновить docs/mcp-server.md (tasking_ux_action/replay).

## Проверки

gofmt не требуется (md); go test ./... — зелёное.
