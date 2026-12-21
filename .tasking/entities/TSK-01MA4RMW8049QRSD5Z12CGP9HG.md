---
schema: 1
id: TSK-01MA4RMW8049QRSD5Z12CGP9HG
kind: task
title: Объяснимый алгоритм похожести
priority: 200
parent: STO-01MA4RJTZ9EQ1N22NKQHZVTF7V
result: 'Реализовано (коммит a99a1a4): внутренний/query/similarity.go — объяснимый локальный score без сети и LLM. SimilarityDocument{Kind, Title, Description, Result, Parent, RelatedTo}; ScoreSimilarity возвращает SimilarityResult{Score ∈ [0,1], Factors []SimilarityFactor{Name, Weight, Score, Terms}} в фиксированном порядке. Нормализация: NFC + lower + токены (буквы/цифры Unicode), стоп-слова ru/en (~27 слов). Текстовые факторы — Dice по множествам токенов (пустое поле → 0), kind/parent — равенство при непустых значениях с обеих сторон, related — Dice по related_to. Явные веса: title 0.40, description 0.25, result 0.15, kind 0.10, parent 0.05, related 0.05 (сумма 1, SimilarityWeights() для объяснения). Совпавшие термины отсортированы; идентичные документы → 1.0, дизъюнктные/пустые → 0. Тесты: сумма весов, идентичные/дизъюнктные, нормализация (case/whitespace/NFC на примере café), частичное пересечение с точной арифметикой вкладов, пустые стороны, parent/related факторы, детерминизм. План-документ дополнен абзацем. Проверки: gofmt, go test ./..., vet, build.'
created_at: 2026-12-18T14:24:41.216323688Z
updated_at: 2026-12-21T14:19:27.261340704Z
completed_at: 2026-12-21T14:19:27.261340704Z
reopened_at: null
deleted_at: null
---

Реализовать локальный score по title, description, result, kind и структурным признакам с явными весами. Нормализовать Unicode/case/whitespace, учитывать русские и английские токены; для каждого кандидата возвращать matched fields/terms и вклад факторов. Зафиксировать диапазон score и поведение пустых/одинаковых текстов без сетевых или LLM-вызовов.
