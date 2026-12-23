---
schema: 1
id: TSK-01MA4X7JEP802JWC41AZTDKMS1
kind: task
title: Представление групп в основном дереве
priority: 500
parent: STO-01MA4X5B1Z3KR4X86A61ZRWC2R
result: |-
    Реализовано представление групп эпиков в основном дереве TUI (коммит в этой сессии).

    ## Что сделано
    - internal/tui/groups.go: модель treeGroups (порядок групп, имена, membership-индекс, узлы), loadTreeGroups через Service.UserGroups (активные группы + активные memberships; удалённые группы/члены — игнор, ошибки user state — в статус-бар, дерево продолжает строиться), узлы групп (ссылка = state.GroupID, метка с числом эпиков, цвет Accent) и постоянная секция «Без группы» (ссылка ungroupedSection, цвет Muted, число эпиков), selectTreeNode маршрутизирует выбор: entity → Select, group/section → showGroupNode.
    - Детали при выборе группы: имя, GRP-ID, список эпиков с ID/заголовком/состоянием или tui.group_empty; Dependencies очищается; a.selected/Session.Selected остаются на последней сущности.
    - app.go refresh(): дерево строится как root → группы (детерминированный порядок Position/ID из GroupStore) → эпики с обычной вложенностью → постоянная секция «Без группы» (всегда, в т.ч. при пустых группах и при отсутствии групп); начальный выбор — первый узел-сущность в порядке дерева (firstEntityNode).
    - session.go: isExpandedID/setBranchExpandedID обобщены на строковые ключи; expand состояния групп и секции сохраняются в Session.Expanded/Collapsed (GRP-ID, ключ tasking.ungrouped) и восстанавливаются после перезапуска; expandAncestors раскрывает группу выбранного эпика (search/ready/формы открывают эпик в его группе).
    - navigation.go: '-'/'+' и пробел/клик работают на узлах групп и секции.
    - Локали: новые ключи tui.tree_ungrouped, tui.group_epics, tui.group_empty добавлены через localetl во все 9 локалей с переводами; localetl validate OK.
    - Тесты internal/tui/groups_test.go: состав секций и count-метки, вложенность сущностей внутри группы, порядок по user state, сводка группы/секции в Details, персистентность collapse/expand группы (перезапуск), selectNode раскрывает группу, удалённая группа уводит эпики в «Без группы», узкие панели 30 колонок с длинным Unicode-именем группы, персистентность секции. Обновлены tree_test.go под новую структуру (высота раскладки, клик по строке story, сравнение колонок по руночной позиции treeColumnOf вместо плоского байтового индекса — старый способ ломался на многобайтовых символах строк над сущностями).

    ## Проверки
    gofmt, go test ./..., go test -race ./internal/tui ./internal/service, go vet ./..., go build ., coverage 83.5% (минимум 60%), localetl validate, demo.gif перезаписан vhs и проверен (длительность 20с, фон Macchiato #212436, сущности фикстуры на месте).

    ## Замечания
    - MCP tree и readiness не изменялись (по ТЗ).
    - Зафиксирован баг BUG-01MAHPQ230RB8G09W4JDWMJ2HD: localetl add --locale all падает при уже существующем ключе в en-US.
    - Управление группами (создание/переименование/удаление/назначение эпиков) — в последующих задачах TSK-01MA4X7JNQ3S7AJTRQ5GYBHJNM и TSK-01MA4X7JVPYT7RKY4EKW0HY91G; README-описание дерева с группами целесообразно добавить вместе с ними.
created_at: 2026-12-18T15:44:48.086925236Z
updated_at: 2026-12-23T15:01:58.398207464Z
completed_at: 2026-12-23T15:01:58.398207464Z
reopened_at: null
deleted_at: null
---

Показывать группы и постоянную секцию «Без группы» с пустыми группами, детерминированным пользовательским порядком и сохранением обычной вложенности сущностей. Navigation, Details, Dependencies, expand/collapse и selected ID работают как прежде; search открывает эпик в его группе, MCP tree и readiness не меняются. Обеспечить узкие панели, темы и длинные Unicode-имена.
