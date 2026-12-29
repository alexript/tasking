---
schema: 1
id: BUG-01MAYKPBF9W1NB27THR30ZABDW
kind: bug
title: Удаление ACP-агента не удаляет запись из файла настроек
priority: 20
parent: TSK-01MACZ745W9HWBESR3A64DHY1X
result: |-
    ## Решение (механизм)

    Выбрана явная семантика удаления ключа (nil-сентинел) в patch-пути конфигурации, без полного снапшота агентов:

    1. internal/tui/settings.go `changedValues`: ключ, присутствовавший в initial, но отсутствующий в current, попадает в patch со значением nil; опустевшая карта (например, textarea «Agents» очищена) тоже даёт nil вместо прежнего пустого map. Неизменённые ключи в patch не попадают — минимальные диффы файлов сохранены.
    2. internal/config/config.go `merge` (путь SaveResource): nil в patch удаляет ключ из файла (рекурсивно для вложенных карт); карта, созданная патчем и оставшаяся пустой (например, удаление агента чужого слоя при несовпадающем scope), в файл не пишется; опустевшая существующая карта сохраняется как пустая (`agents: {}`), честно отражая «в этом слое агентов нет».
    3. `mergeWithSource` (загрузка слоёв): явный null в YAML-файле слоя означает «слой не задаёт значение» — нижние слои применяются как раньше (project `theme:` null не убивает user-тему, null-агент не удаляет user-агента).
    4. `mergeSessionValues`: nil в patch удаляет ключ из session-оверрайдов (removeSessionValues уже так работал), временное применение не оставляет nil-мусора.

    Слои: удаление применяется только к файлу выбранного Scope. Агент из user-слоя при Scope=project не удаляется — остаётся inherited (симметрично Reset). После Save reloadWithMessage перечитывает эффективную конфигурацию, и «удалённый» агент больше не возвращается в textarea/выпадающий список (раньше возвращался из слитого конфига — п.4 бага).

    ## Проверки

    - Юнит: TestChangedValuesDetectsDeletions, TestSessionValuesTreatNilAsDelete (tui); TestMergeDeletionSemantics, TestSaveRemovesDeletedAgent, TestApplySkipsNullLayerValues (config).
    - tcell.SimulationScreen 120×40: TestAgentSettingsDeleteRemovesFromUserConfigFile — удалить одного из двух агентов → Save → в файле только оставшийся, после reload список без удалённого; удалить последнего → в файле `agents: {}`, после рестарта приложения список пуст. TestAgentSettingsDeleteProjectScopeKeepsUserLayer — Scope=project удаляет агента из .tasking/config.yaml (schema_version сохранён), user-слой не тронут, после reload остался только user-агент.
    - gofmt, go test ./..., go test -race ./..., go vet ./..., go build ., coverage ≥ 60% — пройдены (race/coverage по итогам прогона, см. коммит).
    - docs/acp-agents.md дополнен: Delete удаляет агента из файла выбранного scope при Save; агенты других слоёв остаются inherited.
    - Наблюдаемый вид экранов и раскладка не менялись — UX baselines, tape/GIF не тронуты.
created_at: 2026-12-28T15:18:21.929352441Z
updated_at: 2026-12-29T07:20:21.511309843Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Наблюдаемое поведение (оператор, 2026-12-28)

В редакторе настроек (Settings → Agents → выбор агента → Delete) удаление ACP-агента убирает запись из выпадающего списка агентов, но не удаляет её из файла настроек: после Save (и после перезапуска) агент остаётся в конфигурации.

## Причина (проверено по коду, 2026-12-28)

1. `AgentEditorScreen.remove` (internal/tui/agent_settings.go:202-221) правит только in-memory YAML в TextArea «Agents» и перестраивает список (`refreshAgents`); файл настроек пишется только общим Save экрана настроек.
2. На Save удаление всё равно не доходит до файла: `SettingsScreen.Save` (internal/tui/settings.go:437-452) вычисляет `patch = changedValues(patch, s.initial)`, а `changedValues` (internal/tui/settings.go:559-577) итерирует только ключи текущего значения — удалённый вложенный ключ (агент) отсутствует в `current` и не попадает в patch ни в каком виде; при удалении последнего агента в patch уходит лишь пустой `agents: {}`.
3. `config.SaveResource` (internal/config/config.go:174-239) читает существующий файл и накладывает patch функцией `merge` (internal/config/config.go:374-404), которая никогда не удаляет ключи: отсутствующий в patch агент переживает запись, а пустой `agents: {}` — no-op для существующей непустой карты агентов в файле.
4. Дополнительно после Save `reloadWithMessage` (internal/tui/settings.go:596-642) заново заполняет TextArea «Agents» из перезагруженной (слитой) конфигурации — «удалённый» агент возвращается в textarea и выпадающий список.

## Требуемое поведение

- Удаление агента в редакторе агентов после Save выбранного scope отражается в файле настроек: запись агента удаляется из YAML, конфигурация после перезагрузки согласована со списком (включая сценарий «удалён последний агент» — ключ `agents` опустошается/удаляется в файле согласно выбранному механизму).
- Семантика различает «агент удалён» и «агент не тронут»: остальные агенты и другие ключи конфигурации не переписываются лишний раз (минимальные диффы файлов, AGENTS.md «Preserve stable file diffs»).
- Механизм решения (явная семантика удаления ключа в config.SaveResource/merge, полный снапшот агентов при Save, или иное) зафиксировать в result; учесть, что `agents` живёт в слоях user и project, а Scope-дропдаун выбирает слой записи.

## Проверки

- Юнит-тесты: `changedValues` фиксирует удаление вложенного ключа; config merge/SaveResource записывает файл без удалённого агента и корректно опустошает `agents` при пустой карте; service SaveConfiguration end-to-end.
- tcell.SimulationScreen: удалить агента → Save → файл на диске не содержит записи агента; после reload выпадающий список без агента; проверить оба scope (user и project, включая валидацию schema_version и автокоммит .tasking/config.yaml).
- Стандартные проверки: gofmt, go test ./..., go test -race ./..., go vet ./..., go build ., coverage ≥ 60%.

## Влияние

Высокое для конфигурации: пользователь считает агента удалённым, но агент продолжает существовать — после перезапуска возвращается в интерфейс, клавиши A/P/W остаются доступными, файл расходится с UI.
