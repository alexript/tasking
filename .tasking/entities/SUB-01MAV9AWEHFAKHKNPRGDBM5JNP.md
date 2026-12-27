---
schema: 1
id: SUB-01MAV9AWEHFAKHKNPRGDBM5JNP
kind: subtask
title: 'Итерация 4: завершение и переоткрытие из lisp'
priority: 30
parent: TSK-01MATDRHG7CCTGDZQB40JK977G
depends_on:
    - SUB-01MAV9AWEHFAKHKNPRGCM778ZK
created_at: 2026-12-27T08:19:37.041696661Z
updated_at: 2026-12-27T08:19:48.487030945Z
completed_at: null
reopened_at: null
deleted_at: null
---

Перенос правил завершения и переоткрытия из Go в lisp-исходники по плану инвентаризации (итерация И4): Complete (ручное завершение листьев, отказ контейнеров с незавершёнными детьми, синхронизация completed_at контейнеров), Reopen (цепочка переоткрытия предков, reopened_at, идемпотентность). Lisp-правила + хост-примитивы; мутации timestamps остаются в Go (хост применяет решения lisp). Поведение не меняется — тесты домена проходят без изменений. Parity-тесты Go vs lisp на фикстурах.

Проверки: gofmt, go test ./..., go test -race ./..., go vet ./..., go build .; отчёт в result.

<!-- tasking-decompose:fingerprint=5eefa8323407f367cbed2aed96c1d8ff0863977dc44cb6deae777e2216d579d4:index=2 -->
