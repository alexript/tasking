---
schema: 1
id: TSK-01MA4S7VGS59TW2TCNCZ9CR9HZ
kind: task
title: Объяснимые рекомендации по приоритетам
priority: 200
parent: STO-01MA4S6K6EAHJYVR0XZ5DDRXGT
result: 'Добавлена версия priority-recommendations-v1 с правилами parent_child_mismatch, sibling_mismatch, unblock_impact и ready_order. Каждая рекомендация содержит stable PR1 ID, current/suggested priority, score, reasons и нормированные factor contributions; поддержаны ancestor/kind/include_done/include_deleted фильтры и общий service wrapper. Порядок детерминирован, записи не выполняются. Обновлён PLAN, добавлены query/service тесты. Коммит: d34991d. Проверки: go test ./..., go vet ./..., go build ., coverage 83.0% проходят; race недоступен на windows/arm64.'
created_at: 2026-12-18T14:35:03.065290206Z
updated_at: 2026-12-22T01:06:22.8036983Z
completed_at: 2026-12-22T01:06:22.8036983Z
reopened_at: null
deleted_at: null
---

Добавить версионированные эвристики для sibling/parent-child несоответствий, блокирующих работ с высоким unblock impact и неоптимального порядка ready candidates. Каждая рекомендация содержит stable ID, rule, current/suggested priority, score, reasons и вклад факторов; это совет без нового доменного инварианта и без утверждений о ручном происхождении значения.
