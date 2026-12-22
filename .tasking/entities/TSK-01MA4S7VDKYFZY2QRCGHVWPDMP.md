---
schema: 1
id: TSK-01MA4S7VDKYFZY2QRCGHVWPDMP
kind: task
title: Метрики приоритетов и контекст сущности
priority: 200
parent: STO-01MA4S6K6EAHJYVR0XZ5DDRXGT
result: 'Добавлены query.EntityPriorityMetrics и service.PriorityMetrics: priority, state, depth с диагностикой неполной иерархии, sibling/branch/project и PickWork positions, direct/transitive unblock impact, фильтры include_done/include_deleted. PickWork и ReadyWork перенесены в общий query-источник без изменения service API. Добавлены регрессионные тесты и раздел PLAN. Коммит: 924434e. Проверки: go test ./..., go vet ./..., go build ., coverage 82.8% проходят; go test -race ./... недоступен на windows/arm64.'
created_at: 2026-12-18T14:35:02.963644095Z
updated_at: 2026-12-22T00:55:04.3050558Z
completed_at: 2026-12-22T00:55:04.3050558Z
reopened_at: null
deleted_at: null
---

Реализовать расчёт текущего priority, относительной позиции в sibling/branch/project, глубины, состояния, direct/transitive unblock impact и позиции PickWork. Вычисления используют один доменный/query источник, не создают новых состояний сущности и явно показывают недостаток данных; done/deleted не смешиваются с активной работой по умолчанию.
