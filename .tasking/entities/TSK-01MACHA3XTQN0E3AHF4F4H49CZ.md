---
schema: 1
id: TSK-01MACHA3XTQN0E3AHF4F4H49CZ
kind: task
title: Демотировать шаблонные заголовки в ранжировании похожести
priority: 200
parent: STO-01MA4RJTZ9EQ1N22NKQHZVTF7V
result: 'Добавлены IDF log((1+N)/(1+df))+1 для title/description в indexed SimilarCandidates, инкрементальные corpus updates Rebuild/Apply/Remove и детерминированное суммирование. SimilarityFactor содержит DistinctiveTerms по IDF; parent-фактор учитывает direct parent или общий root epic. Регрессионный fixture подтверждает демотирование MCP/tasking шаблонов, приоритет same-branch, distinctive locale и восстановление score после Remove; существующие similarity/similar/index тесты проходят. PLAN/README фиксируют порог 0.45 + ручной отбор + повторный поиск после связывания. Коммит: ea02058. go test ./..., go vet ./..., go build . и coverage 83.2% проходят; race недоступен на windows/arm64.'
created_at: 2026-12-21T14:50:24.058933548Z
updated_at: 2026-12-22T02:43:23.7606266Z
completed_at: 2026-12-22T02:43:23.7606266Z
reopened_at: null
deleted_at: null
---

**Источник**: проба автосвязывания на реальных данных проекта 2026-12-21 (112 живых task/subtask/bug через service.SimilarCandidates, limit 3, min_score 0.2).

**Проблема**: кросс-эпические пары с шаблонными заголовками набирают 0.45–0.55 и неотличимы от осмысленных пар:
- «Документация и стандартные проверки» (TSK-01MA4RPG9C03XQFS3CPGDPAKJC) ↔ «Документация и стандартные проверки группировки» (TSK-01MA4X8HHZ9Z4S7SBX284ZD5K7) — 0.552 при разных эпиках (связи и группировка);
- «Concurrency и регрессионные тесты связей» (TSK-01MA4RPG4WHV7RSNXW2RGB55XT) ↔ «Регрессионные и concurrency-тесты приоритетов» (TSK-01MA4SA1MJC3FA8JXAZXYGGA8F) — 0.458;
- «MCP tasking_find_similar» (TSK-01MA4RNS4ZNEGJMSFY81QX27EC) ↔ «MCP tasking_find_complex_tasks» (TSK-01MA4SR626AE99FCX7G4RM1GDS) — 0.522, разные фичи;
- «MCP tasking_regression_plan_create» (TSK-01MA4VB6HVDEA1F0HV1N6NECCK) ↔ «MCP tasking_regression_run_record» (TSK-01MA4VB78QA4GRQKQ98ADTDDQ3) — 0.461.

При этом осмысленные пары лежат в том же диапазоне: «Сценарий редактора зависимостей» ↔ «Сценарий ошибок зависимостей» (0.453, одна story), docs-пара одной story — 0.572. Один порог min_score классы не разделяет; при пробе связывались только пары с ручным семантическим отбором.

**Что сделать** (доработка, не дефект реализации):
- добавить корпусное взвешивание токенов поверх Dice (IDF по заголовкам/описаниям из derived index, инкрементальное обновление), понижая вклад токенов, встречающихся в большой доле документов;
- показать «различительные термины» в Factors/terms, чтобы объяснение позволяло отличить шаблонное совпадение от содержательного;
- при необходимости пересмотреть баланс весов title 0.40 / description 0.25;
- задокументировать практический рецепт применения: порог + ручной отбор + повторный прогон после каждого связывания.

**Ограничения**: детерминизм (неизменный индекс — неизменный список и причины), отсутствие сети/LLM, совместимость с MCP-подбором родителя (TSK-01MA4SH6BNXV60SHR61JVWXZHF).

**Критерий готовности**: регрессионный fixture с шаблонными заголовками, в котором кросс-эпические пары при равном пересечении токенов ранжируются ниже одно-эпических; существующие тесты similarity/similar проходят; стандартные gofmt/test/race/vet/build/coverage проходят; рекомендация по порогу зафиксирована в PLAN/README.
