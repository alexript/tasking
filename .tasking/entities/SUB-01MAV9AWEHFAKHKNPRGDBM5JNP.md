---
schema: 1
id: SUB-01MAV9AWEHFAKHKNPRGDBM5JNP
kind: subtask
title: 'Итерация 4: завершение и переоткрытие из lisp'
priority: 30
parent: TSK-01MATDRHG7CCTGDZQB40JK977G
depends_on:
    - SUB-01MAV9AWEHFAKHKNPRGCM778ZK
result: 'Итерация 4 выполнена (коммит 90a1a7b). Правила завершения и переоткрытия исполняются из lisp; мутации timestamps остаются в Go (хост применяет решения lisp). builtin/completion.lisp определяет: completionClassRule(id) — классификацию ручного завершения как missing/hidden/container/blocked/result_required/already_done/ok в порядке проверок domain.Complete (container — epic/story или сущность с активными детьми; проверка отчёта идёт перед already-done ноупом, зеркало ValidateCompletionResult); reopenRule(id) — список сущностей для переоткрытия в порядке цепочки вверх либо пустой список при no-op (условие domain.Reopen: маркер завершения или вычисленное done на ВИДИМОЙ сущности — скрытые читаются как deleted, а не done; этот нюанс пойман parity-тестами на удалённых сущностях фикстуры). Хост-примитивы: entityResultEmpty (пустой отчёт, зеркало проверки результата), entityReopenChain (затронутые предки в порядке цепочки с защитой от циклов родителей, зеркало обхода domain.Reopen); HostEntity обзавёлся полем Result, DomainView его заполняет. EntityView.CompletionClass и EntityView.ReopenChain: lisp-hook при наличии (с валидацией класса / известности сущностей цепочки), иначе встроенные Go-правила. Parity: ожидаемый класс завершения выводится из реального поведения домена (errors.Is по ErrEntityNotFound/ErrNotManuallyCompletable/ErrEntityBlocked/ErrResultRequired от domain.Complete на клоне + исходный маркер CompletedAt для already_done); ожидаемая цепочка переоткрытия — из domain.Reopen на клоне; обе сверки идут по КАЖДОЙ сущности фикстуры (включая удалённых и завершённых) на обоих путях (hook и fallback); тесты домена не менялись и проходят. Контракт хоста в плане проекта дополнен примитивами и hook итерации 4. Замер (111 сущности, полный проход, Xeon Gold 6240): completionClass через lisp 3,9 мс (~35 мкс/вызов) против Go-fallback 10,5 мкс (~94 нс/сущность); reopenChain через lisp 489 мкс (~4,4 мкс/вызов) против Go 29 мкс (~261 нс/сущность) — оверхед вызова интерпретатора, операции write-path; горячие пути проекта на lisp не переключались. Проверки: gofmt, go test ./..., go test -race ./internal/logic/, go vet ./..., go build . — все пройдены.'
created_at: 2026-12-27T08:19:37.041696661Z
updated_at: 2026-12-27T08:54:17.776881769Z
completed_at: 2026-12-27T08:54:17.776881769Z
reopened_at: null
deleted_at: null
---

Перенос правил завершения и переоткрытия из Go в lisp-исходники по плану инвентаризации (итерация И4): Complete (ручное завершение листьев, отказ контейнеров с незавершёнными детьми, синхронизация completed_at контейнеров), Reopen (цепочка переоткрытия предков, reopened_at, идемпотентность). Lisp-правила + хост-примитивы; мутации timestamps остаются в Go (хост применяет решения lisp). Поведение не меняется — тесты домена проходят без изменений. Parity-тесты Go vs lisp на фикстурах.

Проверки: gofmt, go test ./..., go test -race ./..., go vet ./..., go build .; отчёт в result.

<!-- tasking-decompose:fingerprint=5eefa8323407f367cbed2aed96c1d8ff0863977dc44cb6deae777e2216d579d4:index=2 -->
