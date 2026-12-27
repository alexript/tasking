---
schema: 1
id: SUB-01MAV9AWEHFAKHKNPRGC987ZX4
kind: subtask
title: 'Итерация 2: граф зависимостей и циклы из lisp'
priority: 10
parent: TSK-01MATDRHG7CCTGDZQB40JK977G
created_at: 2026-12-27T08:19:37.041696661Z
updated_at: 2026-12-27T08:19:37.041696661Z
completed_at: null
reopened_at: null
deleted_at: null
---

Перенос правил графа зависимостей из Go в lisp-исходники по плану инвентаризации (TSK-01MATDQBJKEN3808GQMX945AY0, итерация И2): cycle detection (dependencyPath, самоссылки), Blocks (обратные ссылки), кросс-валидация зависимостей (отсутствующие, скрытые). Lisp-предикаты + хост-примитивы; поведение и доменные инварианты не меняются — существующие тесты домена проходят без изменений. Parity-тесты Go vs lisp на фикстурах. Замер производительности hot-path до/после на реалистичных данных.

Проверки: gofmt, go test ./..., go test -race ./..., go vet ./..., go build .; отчёт о замере в result.

<!-- tasking-decompose:fingerprint=5eefa8323407f367cbed2aed96c1d8ff0863977dc44cb6deae777e2216d579d4:index=0 -->
