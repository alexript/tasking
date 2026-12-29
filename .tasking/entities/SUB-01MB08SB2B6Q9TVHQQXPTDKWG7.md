---
schema: 1
id: SUB-01MB08SB2B6Q9TVHQQXPTDKWG7
kind: subtask
title: Инкрементальные доменные индексы состояний и зависимостей в query
priority: 20
parent: TSK-01MAZZMPXN3XWVZF9K950MYBQT
depends_on:
    - SUB-01MB08SB2B6Q9TVHQQXNND59CN
result: |-
    Механизм: в query.Index добавлены пер-сущностные кэши производных состояний hidden/done (map[ID]bool), ByState строится из них. Функции computeHidden/computeDone (Rebuild) и recomputeHidden/recomputeDone/recomputeState (refreshStates) повторяют семантику domain.IsHidden/IsDone/EntityState локально: скрытие считается сверху вниз (собственный DeletedAt + скрытие родителя), done — снизу вверх по активным детям (лист: не epic/story и CompletedAt; контейнер: все дети done + правило ReopenedAt — «ребёнок завершился после ReopenedAt»), state — из кэшей + ByDependency/ByParent (отсутствующая зависимость = blocked, скрытая — игнор). Затронутое множество на Apply/Remove/ApplyExternal: сущность + поддерево потомков + цепочки предков старого и нового родителя + транзитивные зависимые (явная очередь по реверс-графу Blocks вместо прежнего ненадёжного расширения мутацией map в range); порядок пересчёта — по глубине (done: от глубоких, hidden: от мелких). Ключи отсутствующих сущностей из кэшей удаляются, для циклов по зависимостям поведение домена сохранено (visiting-guard).

    Реверс-граф: pick_work/ReadyWork строят reverseDependencies(entities) один раз на выборку; BFS разблокировок читает его вместо domain.Blocks (O(V·E) на шаг → O(deg)); то же в unblockImpactRecommendations/readyOrderRecommendations. Замена domain.Blocks в TUI-горячем пути — следующий подшаг (SUB-01MB08SB2B6Q9TVHQQXQ2HW5AQ): для этого добавлены Service.EntityState/IsDone/IsHidden/BlockedBy (через кэш индекса, без клонирования карты) и Index.State/IsDone/IsHidden.

    Эквивалентность: randomized-тест (120 мутаций: complete/reopen/delete/restore/move/dependencies, после каждого — сверка State/IsDone/IsHidden/BlockedBy всех сущностей с domain + сверка с rebuild) в internal/query/index_states_test.go; отдельные тесты на цикл зависимостей, правило ReopenedAt, скрытие при удалении предка; service-тесты Service.* vs domain по всем шагам жизненного цикла и после ApplyExternal (внешнее завершение и удаление файла). assertMatchesRebuild расширен полями hidden/done. Все тесты, race, vet, build зелёные; покрытие 84.8%.

    Замеры (1000 сущностей, Xeon 6240): BenchmarkIndexBuild 66.3ms → 14.1ms/op (4.7×); BenchmarkIndexApply 400.8µs → 399.7µs по времени, но 54.1KB → 10.1KB B/op (5×) и 66 → 51 allocs; BenchmarkPickWork ~278ms → ~281ms (шум) — оставшееся O(N²) pick_work даёт per-candidate domain.IsDone/IsHidden/ActiveChildren на полных картах; это кандидат на следующий шаг (index-aware выборка работы), сюда не входит по описанию. Найденный при работе артефакт: прежний refreshStates расширял затронутое множество мутацией map во время range (Go не гарантирует обход добавленных ключей) — транзитивные зависимые могли не пересчитываться; исправлено явной очередью (коммит 053237d).
created_at: 2026-12-29T06:46:14.347439301Z
updated_at: 2026-12-29T07:07:45.548238927Z
completed_at: 2026-12-29T07:07:45.548238927Z
reopened_at: null
deleted_at: null
---

Добавить в query.Index инкрементальный кэш производных состояний (done/blocked/open/ready/hidden) по образцу существующих StateIDs/rebuildStates/Apply: пересчёт только затронутых сущностей и поддеревьев при Apply/Remove/ApplyExternal вместо полного обхода графа на каждый запрос; сервисный доступ к состоянию сущности без вычисления с нуля. Реверс-граф зависимостей для замены domain.Blocks в горячем пути. Тесты эквивалентности прямому вычислению domain.EntityState/IsDone/Blocks: циклы зависимостей, удалённые, reopen, внешние изменения через ApplyExternal.

<!-- tasking-decompose:fingerprint=2726cf403095c1166332bbb9c9a7d1cfd0c8c731ec6d3f116741a94fc5d79152:index=1 -->
