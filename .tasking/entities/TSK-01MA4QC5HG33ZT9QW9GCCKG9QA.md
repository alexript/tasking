---
schema: 1
id: TSK-01MA4QC5HG33ZT9QW9GCCKG9QA
kind: task
title: Сценарий агента для рекомендованной работы
priority: 700
parent: STO-01MA4Q5N7Z7AXSJDA16RV0H83M
result: 'Добавлен `.tasking/ux/scenarios/agent-pick-work.yaml` (version 1): Blocking subtask и Blocked task, изначально нет eligible ready work. Цель покрывает W с blocked candidate/dependency без запуска неверного контекста, managed external completion blocker с result, повторный W с deterministic selection, stable ID, priority/direct/transitive impact и selection mode, fake prompt, повторную рекомендацию без мутаций и Esc. 9 criteria покрывают blocked view, отсутствие agent, recommended session/reason/prompt, повтор и entity_count=5. StartUXDriver и Agent тесты проходят на обоих размерах; tasking_validate valid=true. Код: commit 7da0767 Add recommended work agent UX scenario.'
created_at: 2026-12-18T14:02:27.248572208Z
updated_at: 2026-12-24T21:57:33.690575Z
completed_at: 2026-12-24T21:57:33.690575Z
reopened_at: null
deleted_at: null
---

Добавить `agent-pick-work`: `W` открывает сессию для детерминированно выбранной листовой работы и показывает причину выбора. При отсутствии ready candidates показать blocked candidates и зависимости без запуска неверного контекста; проверить, что рекомендация сама не меняет сущности.
