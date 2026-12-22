---
schema: 1
id: TSK-01MA4SR645898NXGWTBJYAGNFP
kind: task
title: MCP tasking_plan_decomposition
priority: 300
parent: STO-01MA4RJV4GEN2V74FHGMGBVMJB
result: |-
    Реализован typed read tool tasking_plan_decomposition (коммит ded0f93).

    ## Что сделано
    - internal/query/plan_decomposition.go: query.PlanDecomposition (decomposition-planner-v1) — по `id` активной task: извлекает самостоятельные результаты из description/result (Markdown list items через complexityWorkItems, иначе разделители через complexityOutcomes), формирует упорядоченные SubtaskDraft {Index, Title (обрезка 80 runes по границе слова), Description (исходная формулировка), Priority (наследуется от source), DependsOnIndexes (пусто в v1 — planner не выдумывает зависимости)}. Output: stable fingerprint (SHA-256 по algorithm version+ID+title+description+result+черновикам — контентный, не зависит от updated_at), complexity signals, ExistingChildren (активные subtask/bug), Warnings (уже есть N активных детей; unclear acceptance; единственный результат; нет извлекаемых результатов). Неоднозначность: длинный неструктурированный текст (≥200 runes или ≥30 слов) с единственным/нулевым извлечённым результатом → needs_clarification + вопрос вместо плана (drafts пустые); optional refinement агента (строки/точки с запятой) служит источником результатов и снимает уточнение (в т.ч. единственный результат от refinement сохраняется как черновик). Ошибки: unknown ID → ErrEntityNotFound, не-task kind и done/deleted state → invalid_argument-совместимые ошибки.
    - internal/service/plan_decomposition.go: обёртка PlanDecomposition под RLock, возвращает plan + storage.Version исходной сущности.
    - internal/mcpserver/plan_tools.go: typed tool DecompositionPlanOutput {algorithm_version, source (EntityView с version), fingerprint, drafts, signals, existing_children, warnings, needs_clarification, questions}; регистрация в registerReadTools; read-only.

    ## Тесты
    - query: 3 черновика из списка (индексы, приоритет, без зависимостей), стабильность и чувствительность fingerprint к изменению описания, обрезка длинных title по границе слова, existing children + три warnings, needs_clarification для длинной прозы, refinement → 2 черновика без уточнения, тривиальное описание → warnings без clarification, валидация (nil index, unknown ID, epic/story, done/deleted).
    - service: сквозной вызов с version == Service.Version, стабильность повтора, ошибки unknown/story/done.
    - mcpserver: happy path (source с digest+exists, черновики, signals), clarification → refinement flow, ошибки not_found/invalid_argument (epic, story, done), read-only (entity count и validate не меняются).
    - Проверки: gofmt, go test ./..., go test -race (query/service/mcpserver), go vet, go build, coverage 83.8% (check-coverage OK); PlanDecomposition 89.2%, большинство хелперов 100%.

    ## Документация
    - README.md: tool в Read-списке + абзац про planner, fingerprint, warnings и clarification/refinement.
    - План-документ DOC-01MAC8TJ9VF5KXW9BJE899823Z (7.2): строка про tasking_plan_decomposition.
created_at: 2026-12-18T14:43:58.213099582Z
updated_at: 2026-12-22T09:22:31.920060264Z
completed_at: 2026-12-22T09:22:31.920060264Z
reopened_at: null
deleted_at: null
---

Добавить read-only typed tool по `id` активной task и optional уточнению агента. Локальный planner выделяет самостоятельные результаты из описания и формирует упорядоченные subtask drafts с title/description, optional priority и dependencies по индексам, сохраняя исходный смысл без выдуманных требований. Output включает stable plan fingerprint, source entity version, complexity signals, warnings и существующих детей; неоднозначный текст возвращает запрос уточнения вместо автоматического плана.
