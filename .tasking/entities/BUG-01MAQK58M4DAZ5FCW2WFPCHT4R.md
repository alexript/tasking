---
schema: 1
id: BUG-01MAQK58M4DAZ5FCW2WFPCHT4R
kind: bug
title: 'UX tree-navigation: Up на первой строке переключает Details на группу вместо карточки Root epic'
priority: 30
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: |-
    Исправлено коммитом a6b75b5.

    ## Причина

    tview.TreeView по Up переводил фокус с первой entity-строки на видимый заголовок группы/Ungrouped; changed-обработчик (selectTreeNode → showGroupNode) переключал Details на сводку группы, не меняя a.selected. Сессионная выборка и отображённый контекст расходились: пользователь терял карточку сущности на границе дерева.

    ## Исправление

    TreeView.InputHandler (internal/tui/tree.go) перехватывает Up: если базовый обработчик перенёс фокус со строки, ссылающейся на сущность (domain.ID), на строку без entity-ссылки (заголовок группы/секции, скрытый корень), фокус возвращается на предыдущую entity-строку — SetCurrentNode вновь вызывает changed и восстанавливает Details. Заголовки групп остаются доступны через Down и мышь; поведение мыши не изменено.

    ## Проверки

    - Новый SimulationScreen-тест TestTreeUpAtFirstEntityKeepsSelectionAndDetails (группированное и негруппированное дерево): граничный Up оставляет фокус, selected_entity_id и Details на сущности; между entity-строками Up/Down работают. Тест воспроизводил баг до исправления.
    - go test ./..., go vet ./..., go build . — зелёно; go test -race ./internal/tui/ — чисто.
    - Сценарий tree-navigation: критерий first_boundary теперь достигается, goal_achieved=true впервые. Baseline обновлён из свежего завершённого детерминированного прогона (тот же коммит) и compare-clean; метрика deadlocks выросла на 1 законно — записанный граничный Up стал честным no-op.
created_at: 2026-12-25T21:54:20.932816402Z
updated_at: 2026-12-26T12:02:03.337110801Z
completed_at: 2026-12-26T12:02:03.337110801Z
reopened_at: null
deleted_at: null
---

## User scenario

tree-navigation (persona newcomer, 120x40, session UXS-01MAQJSC89N9TQQYR2BD29G81E)

## Steps to reproduce

1. Open the main page with the fixture tree expanded and Root epic selected.
2. Press Up until the first entity row is reached (Root epic selected, Details shows the Root epic entity card).
3. Press Up once more.

## Expected

Selection stays on Root epic and Details keeps showing the Root epic entity card (scenario criterion first_boundary wording: "Up at the first row leaves Root epic selected and visible in Details").

## Actual

selected_entity_id stays EPI-... (Root epic), but the tree focus moves to the "Ungrouped" group header row and Details switches from the entity card to the group listing ("Ungrouped", "Epics", "- EPI-... Root epic [open]"); the Dependencies panel is emptied. Pressing Down returns to the Root epic entity card. Report: RPT-01MAQJSC89N9TQQYR2BD29G81E, finding FND-000002 (steps 16-18).

## Impact

At the top boundary the Details context silently changes to the group listing: a user inspecting Root epic details loses them on an extra Up press, and the selected entity ID no longer corresponds to the Details view style.

## Suggestion

Keep the entity selection and its Details when Up is pressed on the first entity row, or make the group header selection update selected_entity_id to a well-defined group state.
