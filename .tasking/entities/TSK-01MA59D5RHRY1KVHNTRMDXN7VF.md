---
schema: 1
id: TSK-01MA59D5RHRY1KVHNTRMDXN7VF
kind: task
title: Самостоятельное переоткрытие сущностей с фиксацией reopened_at
priority: 0
parent: STO-01MA59D4VXYZ507BS7FMHYCQHY
result: 'Добавлено nullable reopened_at для всех entity kinds: UTC RFC3339 deterministic front matter после completed_at, обратная совместимость со старыми файлами, deep clone, EntityView/tree/resources и canonical Markdown. Reopen работает по marker или computed StateDone для task/story/epic с завершёнными потомками, очищает completed_at и ставит один injectable timestamp цели и всем автоматически переоткрытым предкам. Открытая сущность и deleted never-completed остаются idempotent no-op без version/file/Git изменений. Явно переоткрытый контейнер не закрывается старыми завершёнными потомками; создание/перемещение новой работы разрешены, последующее completion сохраняет reopened_at и обновляет completed_at. Scoped synchronization применяет bypass только связанным parent chains для create/complete/move/delete/restore; unrelated операции, result-only edits и deleted entities не отменяют explicit reopen. Один reopen ChangeSet включает всю ветвь. TUI toggle использует computed StateDone и показывает локализованную дату; добавлены все 9 locale labels. Реальный MCP stdio и SimulationScreen проверены. PLAN/README обновлены. Три итерации независимого ревью: исправлены unrelated structural completion, computed-done nil marker, result-only completion, deleted no-op и label formatting; финальных замечаний нет. Пройдены gofmt, git diff --check, go test ./..., go test -race ./..., go vet ./..., go build . и coverage: total 84.2%, domain 77.9%, service 85.8%, storage 79.1%. Отдельно зарегистрирован BUG-01MA5G2N9FRNSNS9QP8BF6MYMY о нестабильной pre-existing UX Draw race; повторный полный race прогон зелёный.'
created_at: 2026-12-18T19:17:34.6090497Z
updated_at: 2026-12-18T21:17:00.702312798Z
completed_at: 2026-12-18T21:17:00.702312798Z
deleted_at: null
---

## Цель
Пользователь должен иметь возможность явно переоткрыть завершённую сущность при обнаружении необходимости доработок или исправления багов. Переоткрытие является самостоятельной операцией жизненного цикла, а не только побочным эффектом изменения потомков. Каждая переоткрытая сущность должна сохранять дату последнего переоткрытия.

## Требования
1. Добавить в доменную модель всех типов сущностей nullable `reopened_at`. Сериализовать его в детерминированном front matter в UTC RFC3339; существующие Markdown-файлы без поля остаются совместимыми.
2. `Reopen` должен явно переводить завершённую сущность в открытое состояние, устанавливать `completed_at = null` и `reopened_at = now` из injectable clock. Операция должна работать в том числе для task/story/epic, все потомки которых завершены: вычисление `done` не должно немедленно отменять явное переоткрытие.
3. Повторный reopen уже открытой сущности остаётся idempotent no-op и не меняет дату. После последующего завершения `completed_at` становится позже `reopened_at`; дата последнего переоткрытия сохраняется для аудита.
4. Автоматическое переоткрытие предков при reopen потомка использует те же правила и фиксирует `reopened_at` у каждого затронутого предка. Создание или перемещение нового потомка под явно переоткрытого родителя разрешено.
5. Обновить доменные вычисления состояния и completion synchronization, Service, Markdown storage, EntityView/resources и MCP `tasking_reopen`, TUI-действие и отображение даты. Изменение проходит через общий Service и один ChangeSet, включая автоматический Git-коммит при включённой настройке.
6. Обновить PLAN.md и README.md: независимая операция, семантика `reopened_at`, поведение контейнеров и представление в MCP/TUI.

## Регрессионные сценарии
- round-trip старого и нового Markdown с `reopened_at`;
- ручной reopen task/story/epic с полностью завершёнными потомками;
- создание бага после reopen родителя без ошибки `invalid_parent`;
- reopen потомка с timestamps у всех автоматически переоткрытых предков;
- idempotent reopen и повторное завершение после доработки;
- реальный MCP stdio-вызов и TUI-сценарий;
- стандартные test, race на поддерживаемой платформе, vet, build и coverage.
