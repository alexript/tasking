---
schema: 1
id: TSK-01MA4R81WGRCEQ61377RRM7HZD
kind: task
title: Browser и предпросмотр UX-ресурсов
priority: 500
parent: STO-01MA4R6G2EVGV3K9Y2826JFBZ3
result: |-
    Реализован единый браузер UX-ресурсов (коммит 6e7bdc2).

    ## Что сделано
    - internal/tui/ux_resources.go: экран UXResourcesScreen — список всех управляемых UX-ресурсов через service.ListUXResources(true): personas (.tasking/ux/personas), scenarios (.tasking/ux/scenarios), skills (.agents/skills/ux-researcher), baselines (.tasking/ux/baselines).
    - Группировка по типу в фиксированном порядке (persona, scenario, skill, baseline) через uxResourceGroups; внутри группы детерминированный порядок по пути из сервиса; групповая метка в secondary-тексте каждого элемента (l10n-ключи tui.ux_group_*).
    - Состояния active/archived: архивные элементы помечены " · archived" (tui.ux_archived) и в предпросмотре.
    - Fuzzy-фильтр: InputField наверху, sahilm/fuzzy.FindFrom по "kind + name/ID + path"; совпадения сохраняют исходный групповой порядок (не пересортируются по score); пустой результат показывает tui.ux_no_resources.
    - Предпросмотр: ID (или имя файла для skill/baseline), digest версии (короткий, через service.ReadUXResource), путь, краткое содержимое (первые 20 строк) и связи: baseline→(persona, scenario) из Report JSON; persona/scenario→baselines, где Report.PersonaID/ScenarioID совпадает; у skill связей нет — "none" (tui.ux_no_relations).
    - Взаимодействие: Up/Down по списку, Down из фильтра в список, Up с первого элемента в фильтр, клик выбирает (tview.List), Enter открывает ResourceEditorScreen, Esc закрывает браузер (страница "ux-resources" → main). Работает одинаково для всех типов.
    - Интеграция с редактором: ResourceEditorScreen.Close возвращает в браузер (с Refresh) когда редактор открыт из браузера; иначе прежнее поведение (main).
    - Регистрация: ActionUXResources ("ux.resources") с клавишей U в app.go; поле App.activeUXResources.

    ## Локализация
    - 13 новых ключей (action.ux_resources, tui.ux_resources, tui.ux_no_resources, tui.ux_group_{persona,scenario,skill,baseline}, tui.ux_id, tui.ux_path, tui.ux_version, tui.ux_relations, tui.ux_no_relations, tui.ux_archived) во всех 9 локалях с реальными переводами (en-US, ru-RU, de-DE, es-ES, fr-FR, it-IT, ja-JP, ko-KR, zh-TW) через localetl; validate и missing чисты (396 ключей).

    ## Тесты
    - internal/tui/ux_resources_test.go: TestUXResourcesBrowserGroupsPreviewAndFilter — fixture из persona+scenario+skill+baseline через service.CreateUXResource + архивирование persona; проверки: порядок групп и маркер archived, отрисовка через tcell.SimulationScreen (UX resources/Personas/Scenarios/Skills/Baselines/Enter open), preview persona (Related: checkout-baseline), scenario, skill (none) и baseline (Personas researcher, Scenarios checkout); fuzzy-фильтр "checkout" → 2 элемента в порядке групп, "zzz" → пусто с сообщением, очистка фильтра; детерминизм повторного Refresh; Enter открывает редактор архивной persona; Close сбрасывает активный экран. TestUXResourcesBrowserEmptyProject — пустое состояние и OpenSelected=nil. TestUXResourcesBrowserKeyBinding — app.handleKey('U') открывает браузер, front page ux-resources, Close возвращает main.
    - Полный tui-пакет проходит (включая редактор ресурсов с новым Close-поведением).

    ## Документация
    - README.md: строка клавиши U в таблице + абзац про браузер.
    - План-документ DOC-01MAC8TJ9VF5KXW9BJE899823Z: новый раздел 6.5 «Браузер UX-ресурсов».
    - docs/demo.tape: добавлен сегмент (создание persona/scenario/skill, клавиша U, фильтр checkout, backspace, Escape); docs/demo.gif перезаписан через vhs (1394856 → 1599763 байт, 11.92s → 13.76s).

    ## Проверки
    - gofmt, go test ./..., go test -race ./internal/tui, go vet, go build, coverage 84.0% (check-coverage OK); новые функции: Close/Refresh/selected/relations 100%, preview 81%, OpenSelected 75%.
created_at: 2026-12-18T14:17:41.008160849Z
updated_at: 2026-12-22T11:14:54.672289859Z
completed_at: 2026-12-22T11:14:54.672289859Z
reopened_at: null
deleted_at: null
---

Реализовать единый экран со списком skill/personas/scenarios/baselines, группировкой по типу, fuzzy-фильтром, состояниями active/archived и детерминированным порядком. Preview показывает ID, версию, путь, краткое содержимое и связи; Up/Down, click, Enter и Esc работают одинаково на всех типах.
