---
schema: 1
id: TSK-01MA4X6PB7RHJ6MTJMSM0XHDDY
kind: task
title: Атомарное XDG-хранилище группировки
priority: 100
parent: STO-01MA4X5AYB5T9ZC8C81MM5MP0X
result: |-
    Реализовано атомарное XDG-хранилище группировки (коммит c8762bf) в internal/state/groups_store.go.

    ## Файлы
    - Группы: `<XDG_STATE_HOME>/tasking/groups/groups/<GRP-ULID>.json` — по одному детерминированному JSON-файлу на группу (MarshalIndent 2, trailing newline, RFC3339 UTC timestamps).
    - Memberships: `groups/memberships/<project-hash>.json` — документ `{schema:1, memberships:[...]}`, отсортированный по EpicID, hash проекта обязателен и проверяется на совпадение.
    - Пользовательский lock: flock на `groups/.lock` (symlink-защита); lock доступен и для транзакций service-уровня (Load→изменить→Save под одним lock).

    ## Свойства
    - Atomic write: временный `.tasking-groups-*.tmp`, chmod 0644, fsync, rename, fsync каталога (кроме Windows); byte-identical no-op без перезаписи.
    - Мягкие tombstones: DeletedAt групп и memberships сохраняются при reload, физического purge нет.
    - Повреждённые записи: LoadGroups возвращает валидные группы плюс joined-ошибку по каждому битому файлу (битый JSON, id не совпадает с именем файла, duplicate id/name, symlink) — валидные группы не теряются; файлы не-JSON игнорируются.
    - Ограничение путей: имена файлов только валидные GRP-ULID и 64-hex hash; неизвестные записи отклоняются строгим декодером.
    - Index: сортировка групп по (Position, ID); membership-индекс по EpicID с защитой от дубликатов.

    ## Проверки
    Round trip, детерминизм байтов между двумя хранилищами, no-op сохранение (mtime), отказ невалидных групп и traversal-имён, повреждённые/mismatch/symlink файлы без потери валидных, дубликаты имён, tombstones, memberships: изоляция проектов, сортировка, дубликаты epic, чужой hash, не-epic ID, tombstone, corrupt/schema ошибки, конкурентные записи 8 writers под flock (race, -count=3). gofmt, go vet, go build, go test ./... — чисто.
created_at: 2026-12-18T15:44:19.303600412Z
updated_at: 2026-12-21T11:34:47.979383161Z
completed_at: 2026-12-21T11:34:47.979383161Z
reopened_at: null
deleted_at: null
---

Реализовать детерминированные YAML/JSON-файлы в XDG state: глобальные определения групп и отдельные memberships по project hash, без записи в репозиторий и project config. Обеспечить atomic write, пользовательский lock, мягкие tombstones, reload и rebuildable indexes, ограничение путей и обработку повреждённых/устаревших записей без потери валидных групп.
