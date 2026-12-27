---
schema: 1
id: SUB-01MAV9AWEHFAKHKNPRGH9BSDA3
kind: subtask
title: 'Итерация 5: валидация иерархии и проекта из lisp'
priority: 40
parent: TSK-01MATDRHG7CCTGDZQB40JK977G
depends_on:
    - SUB-01MAV9AWEHFAKHKNPRGDBM5JNP
created_at: 2026-12-27T08:19:37.041696661Z
updated_at: 2026-12-27T08:19:48.829732687Z
completed_at: null
reopened_at: null
deleted_at: null
---

Перенос правил валидации иерархии из Go в lisp-исходники по плану инвентаризации (итерация И5): ValidateParent/ValidateParentAvailability/ValidateParentForCreation, правила Move/Rename, кросс-валидация проекта ValidateEntities (missing parent/dependency/relation, invalid kinds, циклы, duplicate relations). Lisp-предикаты + хост-примитивы; поведение и доменные инварианты не меняются — существующие тесты домена проходят без изменений. Parity-тесты Go vs lisp на фикстурах.

Проверки: gofmt, go test ./..., go test -race ./..., go vet ./..., go build .; итоговый отчёт по итерациям 2–5 в result родительской задачи.

<!-- tasking-decompose:fingerprint=5eefa8323407f367cbed2aed96c1d8ff0863977dc44cb6deae777e2216d579d4:index=3 -->
