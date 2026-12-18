---
schema: 1
id: TSK-01MA4S7VDKYFZY2QRCGHVWPDMP
kind: task
title: Метрики приоритетов и контекст сущности
priority: 200
parent: STO-01MA4S6K6EAHJYVR0XZ5DDRXGT
created_at: 2026-12-18T14:35:02.963644095Z
updated_at: 2026-12-18T15:20:00.405337437Z
completed_at: null
deleted_at: null
---

Реализовать расчёт текущего priority, относительной позиции в sibling/branch/project, глубины, состояния, direct/transitive unblock impact и позиции PickWork. Вычисления используют один доменный/query источник, не создают новых состояний сущности и явно показывают недостаток данных; done/deleted не смешиваются с активной работой по умолчанию.
