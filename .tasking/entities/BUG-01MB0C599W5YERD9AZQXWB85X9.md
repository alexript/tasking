---
schema: 1
id: BUG-01MB0C599W5YERD9AZQXWB85X9
kind: bug
title: 'UX-сессии протекают: пользовательские epic-группы из XDG state попадают в изолированный проект'
priority: 200
parent: TSK-01MA25V5VEJF1H2D0DWD39M9BS
related_to:
    - BUG-01MB3KKRJKDKQ9M51Z4PCSMS0V
created_at: 2026-12-29T07:45:11.484274161Z
updated_at: 2026-12-30T13:53:58.40311205Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Что произошло (2026-12-29, UX-сессия documents-markdown-view RPT-01MB0BPKSFM190A7MGJJRE1348)

UX-сессия запускается на свежем изолированном корне /tmp/tasking-ux-33694361 с фикстурой без групп, но в дереве главного экрана отображаются фантомные секции групп: «Research renamed renamed · 0», «Research · 0», «Ungrouped · 1». Те же строки присутствуют в снапшотах существующих baselines (documents-markdown-view, complete-reopen-hierarchy, dependency-readiness, find-and-edit-task, grouping-newcomer, ready-work-ranking, regression-plan-newcomer, search-entity-filters, search-fuzzy-unicode, search-group-sort) — то есть дефект воспроизводится в каждой свежей UX-сессии.

## Причина (проверено по коду и состоянию машины)

Определения epic-групп хранятся не в проекте, а в пользовательском XDG state: internal/state/groups_store.go строит путь stateDirectory()/tasking/groups (на этой машине ~/.local/state/tasking/groups/groups/*.json, где лежат GRP-01MAS6YP4FM6KBJ39FZM1GR9T1 «Research renamed renamed» и GRP-01MAS78VT52E8TG9SCFS27Z589 «Research», созданные 2026-12-26). UX-драйвер изолирует корень проекта, конфигурацию и session state (TSK-01MA25V5VEJF1H2D0DWD39M9BS: «не изменять XDG-переменные процесса», «session state не записывается»), но ЧТЕНИЕ групп из пользовательского XDG state не изолируется — пользовательские группы протекают в изолированное дерево с пустыми членствами (счётчики 0, эпик попадает в «Ungrouped»).

## Влияние

- Дерево каждого изолированного UX-проекта показывает чужие группы — сессии не воспроизводимы между машинами/пользователями, а baselines фиксируют машинно-зависимый вид.
- compare/replay двух запусков на одной машине не ловит это как регрессию (одинаково «грязно»), но на другой машине baseline расходится.
- Пользователь, создавший группы, видит их в «чужом» временном проекте UX-сессии.

## Предлагаемое решение (обсудить при взятии)

- В исследовательском конструкторе App подменять источник групп: пустой GroupStore на временном каталоге (по образу изоляции session state) либо флаг «игнорировать пользовательские группы» в research-зависимостях; решить, должно ли реальное приложение продолжать читать группы из XDG.
- Проверить другие глобальные чтения из XDG state в UX-сессии (groups_store.lock, memberships) на тот же класс протечки.
- Регрессионный тест: пользовательский XDG state с группой + UX-сессия на фикстуре без групп → дерево не содержит секции группы.
- После исправления: baselines, содержащие фантомные строки, обновить из свежих finished-прогонов (массовая операция по правилам AGENTS.md: tasking_server_info на server_stale, перезапуск MCP-процесса).

## Доказательства

- Снапшоты шагов RPT-01MB0BPKSFM190A7MGJJRE1348 (шаг 1, controls.main.entities.text: строки «Research renamed renamed · 0» и «Research · 0»).
- ~/.local/state/tasking/groups/groups/{GRP-01MAS6YP4FM6KBJ39FZM1GR9T1,GRP-01MAS78VT52E8TG9SCFS27Z589}.json.
- internal/state/groups_store.go:23 (путь каталога групп в XDG state).
