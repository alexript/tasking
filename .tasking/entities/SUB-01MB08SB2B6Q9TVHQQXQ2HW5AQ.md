---
schema: 1
id: SUB-01MB08SB2B6Q9TVHQQXQ2HW5AQ
kind: subtask
title: Точечные сервисные выборки для TUI вместо полного снапшота
priority: 30
parent: TSK-01MAZZMPXN3XWVZF9K950MYBQT
depends_on:
    - SUB-01MB08SB2B6Q9TVHQQXNND59CN
    - SUB-01MB08SB2B6Q9TVHQQXPTDKWG7
result: |-
    Добавлен точечный сервисный API выборок для TUI вместо полного снапшота (внутренний service/selection.go):
    - Service.Selection(id) — выбранная сущность (клон) + кэшированное состояние + ссылки зависимостей (в порядке объявления, Missing для висячих ID) + ссылки блокирующих (из обратного графа зависимостей, отсортированы); Service.Refs(ids) — сводные ссылки по списку ID (для групповых узлов).
    - App.Select использует Selection вместо Service.Entities(): исключён клон всей карты сущностей (510 фикстурных сущностей) на каждый шаг навигации; рендеринг Details/Dependencies байт-в-байт сохранён (включая «(missing)» для висячих зависимостей).
    - App.refresh: удалён мёртвый дублирующий индекс TUI (поле App.Index, query.NewIndex в newAppBase, Rebuild(Service.Entities()) в refresh, Apply/Remove в watch.go, проверки в watch_test.go) — индекс писался, но никогда не читался; refresh() перестал клонировать карту и перестраивать индекс.
    - Навигационные действия d/b (navigation.go) переведены на кэшированные Service.IsDone/IsHidden/BlockedBy вместо domain.BlockedDependencies/Blocks(Service.Entities(), ...) с сохранением семантики (включая висячие зависимости и удалённых зависимых).
    - showGroupNode (groups.go) использует Service.Refs вместо Entities().

    Бенчмарки (Xeon Gold 6240, фикс. 510 сущностей, медиана count=3, до → после):
    - App.Select: ~6.5 ms → ~4.8 ms (−26%), 907 KB → 751 KB, 14448 → 13685 allocs/op (минус клон карты: −156 KB, −763 allocs на каждый шаг навигации);
    - App.Refresh: ~147 ms → ~63 ms (−57%), 6007 KB → 1724 KB, 73506 → 37330 allocs/op.

    Проверки: gofmt; go test ./... — все пакеты; go test -race по service/tui/query — чисто; go vet ./...; go build .; покрытие 84.9% (порог 60%). Публичный API сервиса только расширен (Entities/Snapshot не удалялись) — MCP, ACP и CLI не затронуты. Новые тесты: internal/service/selection_test.go (состояния, висячие и удалённые ссылки, клонирование, сортировка Blocks, ErrEntityNotFound), internal/tui/selection_test.go (рендеринг зависимостей и блокирующих из Selection). Наблюдаемое поведение TUI не изменилось — UX baselines и tape/GIF не трогались.
created_at: 2026-12-29T06:46:14.347439301Z
updated_at: 2026-12-29T08:57:53.618040404Z
completed_at: 2026-12-29T08:57:53.618040404Z
reopened_at: null
deleted_at: null
---

Сервисный API для TUI вида «выбранная сущность + состояние + зависимости + блокирующие» без клонирования всей карты сущностей на каждый шаг; исключить Service.Entities/Snapshot/cloneEntities из горячего пути Select и App.refresh. Публичный API сервиса не должен ломать MCP, ACP и CLI; гонок нет (go test -race).

<!-- tasking-decompose:fingerprint=2726cf403095c1166332bbb9c9a7d1cfd0c8c731ec6d3f116741a94fc5d79152:index=2 -->
