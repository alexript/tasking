---
schema: 1
id: SUB-01MB08SB2B6Q9TVHQQXXJJ3ZY2
kind: subtask
title: Финальные замеры, эквивалентность и документация
priority: 40
parent: TSK-01MAZZMPXN3XWVZF9K950MYBQT
depends_on:
    - SUB-01MB08SB2B6Q9TVHQQXPTDKWG7
    - SUB-01MB08SB2B6Q9TVHQQXQ2HW5AQ
    - SUB-01MB08SB2B6Q9TVHQQXTWB5T9T
result: |-
    Выполнено. Полный сводный отчёт (архитектура всех 4 кодовых подзадач, таблица бенчмарков до/после, эквивалентность, SimulationScreen, UX replay/compare, покрытие) также записан в поле `result` родительской задачи `TSK-01MAZZMPXN3XWVZF9K950MYBQT` через `tasking_update`.

    ## Бенчмарки до/после и стоимость шага выделения по размерам фикстур
    Снято на одной машине (Intel Xeon Gold 6240 @ 2.60GHz, 2 CPU): «до» — во временном git worktree на коммите `b450e76` (коммит базовых бенчмарков до оптимизаций `053237d`), «после» — на актуальном HEAD; параметры `-benchtime 1s -count=3 -benchmem`, ниже медианы 3 прогонов. Worktree после замеров удалён.

    Размеры фикстур `newBenchmarkApp`: tasks=50 → 160 сущностей, tasks=100 → 310, tasks=200 → 560, tasks=400 → 1060.

    - `BenchmarkAppSelect` (560 сущ.): **4 285 537 ns / 907 338 B / 14 448 allocs → 30 692 ns / 21 654 B / 99 allocs** — ускорение **139.6×**, память −97.6%, аллокации −99.3%.
    - `SelectScaling` (медиана ns → после; allocs до → после):
      - tasks=50 (160 сущ.): 4.41 ms → **22.34 µs** (197×), allocs 13 837 → **88**;
      - tasks=100 (310 сущ.): 4.12 ms → **26.57 µs** (155×), allocs 14 048 → **99**;
      - tasks=200 (560 сущ.): 4.65 ms → **26.62 µs** (175×), allocs 14 448 → **99**;
      - tasks=400 (1060 сущ.): 5.08 ms → **24.19 µs** (210×), allocs 15 299 → **99**.
      Итог масштабирования: при росте числа сущностей в 6.6 раз (160 → 1060) время шага выделения после оптимизаций остаётся плоским (22–27 µs в пределах шума) и почти константны аллокации (88–99 против роста 13 837 → 15 299 до оптимизаций). Критерий почти константной стоимости шага подтверждён.
    - `BenchmarkAppRefresh` (кэш дерева без изменений): 101.76 ms → **0.405 ms** (251×), B 5.93 MB → 37.5 KB, allocs 72 735 → 691.
    - Полный ребилд дерева `BenchmarkAppRefreshRebuild` (новый, сброс кэша каждую итерацию): медиана **35.46 ms** (21 367 allocs) — против ~101.8 ms прежнего `refresh` (~2.9× быстрее даже ребилд).
    - `BenchmarkRenderMarkdown`: до (без кэша) медиана 13.11 ms (значения 5.20, 13.11, 13.77 ms), после (cache hit) **2.83 µs** (8 allocs); путь промаха `BenchmarkRenderMarkdownUncached` с пулом рендереров — медиана **4.18 ms** (против ~5.2–13.8 ms создания рендерера с нуля).
    - `ServiceEntities` как эталон полного клона: ~222 µs / 157 KB / 764 allocs до и после — и теперь не вызывается на шаге `Select`. `domain.EntityState` ~39 µs / 0 B и `domain.Blocks` ~10.3 µs / 40 B остаются эталоном доменных вычислений.

    ## Тесты эквивалентности и SimulationScreen 120×40 / 80×24
    - Тесты эквивалентности индексов/кэшей прямому домену (случайные мутации, циклы зависимостей, reopen/`ReopenedAt`, удалённые, `ApplyExternal`, cached vs uncached markdown, инвалидация дерева/подсказок) повторно прогнаны `go test -race ./internal/query ./internal/service -count=1` и полными прогонами — PASS.
    - Добавлен новый end-to-end SimulationScreen тест `TestCachedMainScreenNavigationResizeAndExternalChanges` в `internal/tui/navigation_perf_test.go` (коммит `036637a`, пройден с `-race`) на обоих размерах **120×40 и 80×24**: клавиатурная навигация `KeyDown` (меняет выделение и Details), collapse/expand ветки `-`/`+` (выделение сохраняется), resize панели клавишами `]`/`[` (высота дерева растёт/возвращается) и суженный терминал, и реальный внешний путь `storage.WatchProject` → `consumeWatcher` → `handleExternal` → `Service.ApplyExternal` → кэшированный `refresh()` при внешней правке Title+Description выбранной сущности и при переименовании соседней сущности — модель и Details/экран обновляются, выделение сохраняется. Подтверждено по коду и тестом: `tree_cache.go` при cache hit вызывает `restoreSelection()` → `Select`, а markdown-кэш ключуется по содержимому, поэтому Description-only внешнее изменение перерисовывает Details.

    ## UX-сценарии без ложных расхождений
    Перед прогонами MCP-бинарник пересобран и процесс перезапущен (`server_stale=false`, commit `036637a`). Изменения behavior-preserving — baselines не перезаписывались. `tasking_ux_replay` + `tasking_ux_compare` по `tree-navigation` и `tree-layout-scrolling`:
    - `tree-navigation` → replay `RPT-01MB3N9YNDTRYE86ZN0ETHPV2M`: `goal_achieved=true` (= source), 12/12 критериев `same=true`; `compare`: `new=[]`, `regressed=[]`, `fixed=[]`, `incompatibilities=[]`, все `delta` = 0.
    - `tree-layout-scrolling` → replay `RPT-01MB3N9ZCP6A083AG8Y68TZK1Z`: `goal_achieved=true` (= source), 11/11 критериев `same=true`; `compare`: `new=[]`, `regressed=[]`, `fixed=[]`, `incompatibilities=[]`, все `delta` = 0.

    ## Документация и стандартные проверки
    - Обновлён product plan `DOC-01MAC8TJ9VF5KXW9BJE899823Z` (через `tasking_document_update`, авто-коммит сервера `9905d96`): в 5.1 «Индексация» описаны инкрементальные кэши `hidden`/`done` и правила инвалидации + точечный сервисный API (`EntityState`/`IsDone`/`IsHidden`/`BlockedBy`/`Selection`/`Refs`), в 6.1 «Основной экран» — отказ от `Service.Entities()` на шаге выбора и архитектура кэшей Markdown (LRU + пул рендереров), дерева (отпечаток + `restoreSelection`) и `HintsFor`.
    - Обновлён `docs/development.md` (коммит `036637a`): раздел «Main-screen caches and hot-path benchmarks» с описанием кэшей и командой запуска бенчмарков.
    - `gofmt`, `go test ./...`, `go test -race ./...`, `go vet ./...`, сборка бинарника — все зелёные; покрытие `check-coverage.sh` = **85.1%** (порог 60%), временный `coverage.out` удалён.
created_at: 2026-12-29T06:46:14.347439301Z
updated_at: 2026-12-30T14:23:59.272800477Z
completed_at: 2026-12-30T14:23:59.272800477Z
reopened_at: null
deleted_at: null
---

Финальные бенчмарки до/после и сравнение стоимости шага выделения на фикстурах разного размера; тесты эквивалентности и go test -race; SimulationScreen 120×40 и 80×24 (навигация, expand/collapse, resize, внешние изменения — данные актуальны, выделение сохраняется); UX-сценарии без ложных расхождений; записи в result родительской задачи и обновление product plan/docs при изменении архитектуры.

<!-- tasking-decompose:fingerprint=2726cf403095c1166332bbb9c9a7d1cfd0c8c731ec6d3f116741a94fc5d79152:index=4 -->
