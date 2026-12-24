---
schema: 1
id: BUG-01MAMP4WA1D03WZNFHGSZ2F8T2
kind: bug
title: TUI completes leaf work without required result
priority: 20
parent: TSK-01MA4Q6WV05J5FVJ9JTNFKV5YC
result: 'Исправлены обе части: `domain.Complete` теперь всегда вызывает `ValidateCompletionResult`, поэтому `CompleteWithVersion` и TUI больше не завершают subtask/bug с пустым результатом. Форма редактирования subtask/bug получила Result с сохранением через `Service.Update`, UX control `entity-form.result` и локализацию во всех 9 локалях через localetl. Регрессионный тест реального event loop проходит InjectKey x → видимая ошибка и ready → Enter → Tab до Result → ввод → Save → повторный x → done; добавлены доменные и форменные проверки для subtask/bug. Устаревшие fixtures переведены на CompleteWithResult или непустой Result. Пройдены gofmt, localetl validate, go test ./..., go vet ./..., go build; demo.gif перезаписан и визуально проверен (99.36 с, маркер и regression detail). `go test -race ./...` недоступен на windows/arm64. Код: commit c01ef71 fix: require and edit leaf completion results.'
created_at: 2026-12-24T18:48:50.7537257Z
updated_at: 2026-12-24T19:27:01.3211804Z
completed_at: 2026-12-24T19:27:01.3211804Z
reopened_at: null
deleted_at: null
---

## User scenario

complete-reopen-hierarchy

## Steps to reproduce

1. Select a ready subtask or bug whose result is empty.
2. Press `x`.
3. Inspect the entity state and open its edit form.

## Expected

Completion rejects an empty result with the visible error `result must contain non-whitespace text`, preserving the ready state. The edit form provides a way to enter and save a result so the next `x` can complete the subtask or bug.

## Actual

The TUI completes the entity without any result. `Service.CompleteWithVersion` calls `domain.Complete`, which omits `ValidateCompletionResult`; the MCP completion path calls `CompleteWithResult` and correctly rejects the same input. The edit form also contains only Title, Description, and Priority, so no TUI path updates `Entity.Result`.

## Impact

The domain rule differs across interfaces, allowing invalid completed subtasks and bugs through the TUI. The requested complete/reopen UX scenario cannot exercise its required error and recovery path.

## Suggested fix

Enforce the result rule in `domain.Complete` for every caller, expose Result in the subtask/bug edit form, persist it through the shared service, and cover the error → edit result → complete path with an event-loop regression test.
