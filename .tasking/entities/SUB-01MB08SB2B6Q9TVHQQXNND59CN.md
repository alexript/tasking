---
schema: 1
id: SUB-01MB08SB2B6Q9TVHQQXNND59CN
kind: subtask
title: Бенчмарки и профилирование горячего пути Select/refresh
priority: 10
parent: TSK-01MAZZMPXN3XWVZF9K950MYBQT
result: |-
    Baseline-замеры горячего пути сняты и зафиксированы (Intel Xeon Gold 6240 @2.60GHz, 2 потока, go test -bench -benchtime 1s -benchmem; фикстура internal/tui/benchmark_test.go: 510 сущностей — 10 эпиков, 50 историй, 200 задач, 200 подзадач, 50 багов, цепочки зависимостей, связи, markdown-описания с кодовыми блоками).

    Результаты (ns/op, B/op, allocs/op):
    - BenchmarkAppSelect: 4.19 ms, 908 KB, 14448 allocs — один шаг выделения на фикстуре 510 сущностей.
    - BenchmarkAppSelectScaling: tasks=50 → 3.89 ms / 794 KB / 13837 allocs; tasks=100 → 4.45 ms; tasks=200 → 5.21 ms; tasks=400 → 5.04 ms / 1055 KB / 15300 allocs.
    - BenchmarkAppRefresh: 91.3 ms, 5.92 MB, 72734 allocs — полная пересборка индекса и дерева на каждое обновление данных.
    - BenchmarkServiceEntities (полный снапшот-клон): 234 µs, 157 KB, 764 allocs.
    - BenchmarkRenderMarkdown: 5.22 ms, 908 KB, 18874 allocs.
    - BenchmarkDomainEntityState: 38.6 µs (0 allocs); BenchmarkDomainBlocks: 10.4 µs (40 B, 2 allocs).

    Выводы для следующих подзадач:
    1. Доминанта шага Select — двойной renderMarkdown (~5 ms из общих 4–5 ms), почти не растёт с N: кэш Markdown-рендера (SUB-01MB08SB2B6Q9TVHQQXTWB5T9T) даст наибольший немедленный выигрыш.
    2. Рост по N умеренный, но устойчивый: +34% времени и +33% аллокаций шага от 50 до 200 tasks; cloneEntities+Entity.Clone = 26% alloc_space профиля, память шага растёт линейно.
    3. CPU-профиль подтверждает O(N)-обходы: map iteration (клоны Snapshot) 13.2% cum, domain.ActiveChildren 23.5% cum, domain.Blocks 4.2% cum, GC scanobject 11.6%.
    4. domain.EntityState/Blocks на текущей величине дёшевы — приоритет подзадачи «Точечные сервисные выборки» ниже кэша Markdown, но для больших N клоны остаются главной линейной статьёй; порядок подзадач сохранён.
    5. App.Refresh ~91 ms — отдельная тяжёлая статья (пересборка индекса из полного клона), учтена в подзадачах 2–3.

    Артефакты: cpu/mem pprof-профили сняты при прогоне (не коммитятся); benchmark-файл internal/tui/benchmark_test.go закоммичен. Проверки: gofmt, go test ./internal/tui, go test -race (tui), go vet ./..., go build — зелёные.
created_at: 2026-12-29T06:46:14.347439301Z
updated_at: 2026-12-29T06:50:57.18604473Z
completed_at: 2026-12-29T06:50:57.18604473Z
reopened_at: null
deleted_at: null
---

Создать бенчмарк-фикстуру на несколько сотен сущностей (эпики/истории/задачи/подзадачи/баги с зависимостями и связями) и benchmark'и горячего пути: Service.Entities, App.Select, App.refresh, renderMarkdown, domain.EntityState, domain.Blocks. Зафиксировать baseline-результаты до оптимизаций в result подзадачи вместе с pprof-профилем узких мест (cpu/alloc). Изменений поведения нет — только измерения.

<!-- tasking-decompose:fingerprint=2726cf403095c1166332bbb9c9a7d1cfd0c8c731ec6d3f116741a94fc5d79152:index=0 -->
