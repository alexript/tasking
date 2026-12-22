---
schema: 1
id: TSK-01MA4SS7D7C89KEG5ZKBNKSN4G
kind: task
title: Транзакционный service DecomposeTask
priority: 400
parent: STO-01MA4RJTS3MTK7MBNKYRBBKZN6
result: |-
    Доработан транзакционный service.CreateSubtaskBatch (коммит 439c8ba) до полного контракта задачи поверх реализации из TSK-01MA4SR667H4HT4V1CGCTYQ0ZJ.

    ## Что добавлено
    - Непустые уникальные titles: validateSubtaskBatch проверяет все черновики пачки (trimmed), пустой title и дубликат (subtask N duplicates subtask M) отклоняют всю пачку до первой записи (domain.ErrInvalidDependency).
    - default_priority.subtask: при nil-приоритете черновика сервис берёт значение из конфига (s.config.Int("default_priority.subtask")) вместо наследования приоритета родителя; явный приоритет используется как есть. MCP-слой продолжает передавать явные приоритеты (родитель/plan drafts), контракт инструмента не изменён.
    - Неоднозначные совпадения повторов — конфликты: дедуп-маркер, найденный более чем в одном активном ребёнке, отклоняет всю пачку (domain.ErrInvalidDependency, обёрнут domain.WithEntityID родителя, в сообщении перечислены ID совпавших детей). Матчинг детей теперь детерминирован (сортировка по ID вместо порядка map-итерации).
    - MCP preview tasking_decompose_task: добавлен action "conflict" (с ExistingID/ExistingState детерминированного младшего совпавшего ребёнка) при неоднозначном маркере; apply возвращает structured invalid_dependency с entity_id родителя без частичной записи.
    - Транзакционность без изменений: project lock, reloadForWrite, staging-валидация до первой записи, ChangeSet "decompose_task" одним коммитом, watcher-события приходят после записи файлов/commit (существующий механизм staged writes).

    ## Тесты
    - service/decompose_test.go: nil-приоритет даёт default_priority.subtask=20 (обновлён старый ассерт на наследование 15); конфиг-оверрайд subtask=33 через config.LoadIsolated+OpenWithCommitter; дубликат title (с нормализацией пробелов) и пустой title отклоняются без записей; неоднозначный маркер (второй ребёнок с тем же маркером, созданный service.Create) отклоняет повтор пачки без записей.
    - mcpserver/decompose_tools_test.go: TestDecomposeTaskToolReportsMarkerConflicts — dry_run показывает planned[0].Action="conflict" с ExistingID/State и planned[1]="create"; apply даёт structured invalid_dependency с entity_id родителя; диск не меняется (14 сущностей).
    - Проверки: gofmt, go test ./..., go test -race ./..., go vet ./..., go build ., coverage 84.0% (check-coverage OK).

    ## Документация
    - README.md: абзац tasking_decompose_task дополнен (уникальные titles, default_priority.subtask, conflict-действие preview).
    - План-документ DOC-01MAC8TJ9VF5KXW9BJE899823Z (7.2): строка инструмента обновлена.
created_at: 2026-12-18T14:44:32.295298832Z
updated_at: 2026-12-22T10:31:36.780542856Z
completed_at: 2026-12-22T10:31:36.780542856Z
reopened_at: null
deleted_at: null
---

Реализовать атомарное создание подзадач через общий application service: допустим только активный неудалённый parent kind task, непустые уникальные titles, default_priority.subtask или явные priority, dependencies только на элементы плана/допустимые сущности с cycle detection. Повтор плана сопоставляет точные существующие дети и возвращает no-op, неоднозначные совпадения — conflicts; project lock, staged writes и rollback исключают частичную декомпозицию, watcher события публикуются после commit.
