---
schema: 1
id: SUB-01MAV9AWEHFAKHKNPRGCM778ZK
kind: subtask
title: 'Итерация 3: правила related_to из lisp'
priority: 20
parent: TSK-01MATDRHG7CCTGDZQB40JK977G
depends_on:
    - SUB-01MAV9AWEHFAKHKNPRGC987ZX4
created_at: 2026-12-27T08:19:37.041696661Z
updated_at: 2026-12-27T08:19:48.012820838Z
completed_at: null
reopened_at: null
deleted_at: null
---

Перенос правил связей related_to из Go в lisp-исходники по плану инвентаризации (итерация И3): LinkRelated/UnlinkRelated (каноническая пара на holder'е, идемпотентность), Related (прямые+обратные ссылки, сортировка). Lisp-предикаты + хост-примитивы; поведение и доменные инварианты не меняются — существующие тесты домена проходят без изменений. Parity-тесты Go vs lisp на фикстурах. Замер производительности до/после.

Проверки: gofmt, go test ./..., go test -race ./..., go vet ./..., go build .; отчёт о замере в result.

<!-- tasking-decompose:fingerprint=5eefa8323407f367cbed2aed96c1d8ff0863977dc44cb6deae777e2216d579d4:index=1 -->
