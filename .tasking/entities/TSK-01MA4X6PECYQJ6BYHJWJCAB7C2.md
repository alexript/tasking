---
schema: 1
id: TSK-01MA4X6PECYQJ6BYHJWJCAB7C2
kind: task
title: Service управления группами и назначениями
priority: 200
parent: STO-01MA4X5AYB5T9ZC8C81MM5MP0X
result: |-
    Реализован service управления группами и назначениями (коммит 5fdacee).

    ## Операции (internal/service/groups.go)
    - CreateGroup(name, position): нормализация имени, отклонение дубликата активного имени по GroupKey (case-insensitive), default position = max+1, событие group.created.
    - RenameGroup: no-op при равных нормализованных именах (без события), отклонение дубликатов и переименования удалённой группы (ErrGroupDeleted), CAS по GroupVersion, событие group.renamed.
    - DeleteGroup: мягкий tombstone группы (DeletedAt/UpdatedAt), memberships не изменяются — эпики логически уходят в «Без группы»; идемпотентно (повтор — no-op без события); entity files не трогаются.
    - RestoreGroup: снятие tombstone без переназначений (исторические memberships остаются), идемпотентно, событие group.restored.
    - AssignEpic: требует существующий активный epic (kind epic, не deleted) и активную группу; повтор то же группы — no-op; назначение в другую группу — ErrEpicAlreadyGrouped (использовать MoveEpic); событие epic.assigned.
    - MoveEpic: атомарная замена в одном файле memberships — старая связь tombstone, новая активная; из ungrouped работает как assign; события epic.moved/epic.assigned.
    - UnassignEpic: tombstone активной связи; без активной связи — no-op; событие epic.unassigned.

    ## Ожидаемые версии
    - internal/state/version.go: StateVersion{Digest,Exists} + StateFileVersion; SaveGroup/SaveMemberships принимают expected *StateVersion с ErrStateConflict при несовпадении; GroupVersion/MembershipsVersion хелперы; CAS-тест на stale-версии.
    - Дубликат memberships проверяется только среди активных записей: tombstone-история одного эпика сохраняется (несколько записей с одним EpicID допустимы).

    ## События user-state
    - internal/state/events.go: GroupEvent (kind, project_hash, group_id, epic_id, at) и process-wide pub/sub SubscribeGroupEvents/PublishGroupEvent (синхронно, безопасно для конкурентной подписки/отписки). Виды: group.created/renamed/deleted/restored, epic.assigned/unassigned/moved.

    ## Проверки
    internal/service/groups_test.go: нормализация и default/explicit position, дубликаты имён, no-op/идемпотентность всех операций, удалённая группа/epic, не-epic ID, история memberships после move/unassign/restore, сохранность entity-версий и описаний, точная последовательность событий. gofmt, go test ./..., race, vet, build — чисто.
created_at: 2026-12-18T15:44:19.404100436Z
updated_at: 2026-12-21T11:41:48.561208317Z
completed_at: 2026-12-21T11:41:48.561208317Z
reopened_at: null
deleted_at: null
---

Добавить Create/Rename/Delete/RestoreGroup и AssignEpic/UnassignEpic/MoveEpic с expected state version. Delete скрывает группу и логически переводит её эпики в ungrouped, не меняя entity files; Restore возвращает группу по явным правилам без неожиданного переназначения. Все операции идемпотентны, детерминированы и публикуют отдельные user-state events.
