---
schema: 1
id: TSK-01MA4T92GAP6H9M7CG53YDZVBK
kind: task
title: Коммиты UX-ресурсов и исключения
priority: 0
parent: STO-01MA4T5DANJ5C4T87882QKRX32
result: 'UX-ресурсы переведены на общий Service/WriteDecorator. SaveUXBaseline выполняет project lock → один ux.save_baseline ChangeSet для canonical JSON, Markdown и вложенных snapshots; MCP использует выбранный пользовательский Service/root, повторный no-op не коммитится, Git failure сохраняет файлы и классифицируется как git_commit_failed. WriteUXResources поддерживает personas/scenarios/baselines и .agents/skills/ux-researcher с allowlist корней. Новый storage batch заранее проверяет все пути/версии, отклоняет symlink-компоненты до записи и включает полный набор артефактов при retry после частичной записи. UX start/action/observe/finish и XDG runs по-прежнему не вызывают коммиты исходного проекта. Добавлены unit/protocol/реальный nested-worktree тесты, README/PLAN и шаблон ux.update обновлены. Независимое ревью выявило symlink/partial-batch риски; исправления повторно ревьюированы, блокирующих замечаний нет. Пройдены gofmt, git diff --check, go test ./..., go test -race ./..., go vet ./..., go build . и coverage-проверка: total 83.9%, service 85.2%, storage 78.9%.'
created_at: 2026-12-18T14:53:11.562761993Z
updated_at: 2026-12-18T19:55:20.178680488Z
completed_at: 2026-12-18T19:55:20.178680488Z
deleted_at: null
---

Фиксировать personas/scenarios/baselines и управляемый `.agents/skills/ux-researcher` после редактирования через Tasking, группируя JSON/Markdown/snapshots одного baseline. UX start/action/observe/finish в isolated temp project и XDG runs не создают коммитов в исходном репозитории; save_baseline из TUI/MCP коммитится только для выбранного пользовательского проекта с проверкой root.
