---
schema: 1
id: SUB-01MAV9AWEHFAKHKNPRGC987ZX4
kind: subtask
title: 'Итерация 2: граф зависимостей и циклы из lisp'
priority: 10
parent: TSK-01MATDRHG7CCTGDZQB40JK977G
result: 'Итерация 2 выполнена (коммит 75ea4b2). Правила графа зависимостей исполняются из lisp: builtin/dependencies.lisp определяет dependencyClassRule(id, dependencyID) — классификацию кандидата в зависимости как invalid_type/self/missing/cycle/hidden/ok в порядке проверок domain.SetDependencies (invalid_type — epic/story с любой стороны; hidden — удалённая цель, которую домен разрешает и пропускает для блокировки). Хост-примитивы: entityBlocks (отсортированные обратные ссылки, зеркало domain.Blocks, прекомпьют в снапшоте), entityDependsPath (достижимость по DependsOn с защитой от циклов, зеркало domain.dependencyPath), kindCanHaveDependencies (зеркало domain.Kind.CanHaveDependencies). EntityView.DependencyClass: lisp-hook при наличии (с валидацией вердикта), иначе встроенная Go-классификация. Parity: ожидаемый вердикт выводится из реального поведения домена (errors.Is по ErrEntityNotFound/ErrInvalidDependency/ErrDependencyCycle от domain.SetDependencies на клоне + domain.IsHidden для hidden) на 15 парах, покрывающих все ветви; отдельный тест документирует случай существующей циклической зависимости (классификатор говорит cycle, SetDependencies ноупит на неизменном множестве); TestBlocksPrimitiveMatchesDomain сверяет entityBlocks с domain.Blocks по всем сущностям фикстуры; тесты домена не менялись и проходят. Контракт хоста в плане проекта (DOC-01MAC8TJ9VF5KXW9BJE899823Z) дополнен примитивами и hook итерации 2. Замер (111 сущности, полный проход, Xeon Gold 6240): entityBlocks через lisp 67 мкс (~0,6 мкс/сущность, снапшот прекомпьют) против domain.Blocks 226 мкс (~2,0 мкс/сущность); dependencyClass через lisp 2,4 мс (~21,7 мкс/вызов) против Go-fallback 7,3 мкс (~66 нс/вызов) — разница ~330x упирается в оверхед вызова интерпретатора (сопоставим с readiness итерации 1); вывод: для валидации на write-path и интерактивной оценки приемлемо, горячие пути проекта на lisp не переключались. Проверки: gofmt, go test ./..., go test -race ./internal/logic/, go vet ./..., go build . — все пройдены.'
created_at: 2026-12-27T08:19:37.041696661Z
updated_at: 2026-12-27T08:36:49.963170185Z
completed_at: 2026-12-27T08:36:49.963170185Z
reopened_at: null
deleted_at: null
---

Перенос правил графа зависимостей из Go в lisp-исходники по плану инвентаризации (TSK-01MATDQBJKEN3808GQMX945AY0, итерация И2): cycle detection (dependencyPath, самоссылки), Blocks (обратные ссылки), кросс-валидация зависимостей (отсутствующие, скрытые). Lisp-предикаты + хост-примитивы; поведение и доменные инварианты не меняются — существующие тесты домена проходят без изменений. Parity-тесты Go vs lisp на фикстурах. Замер производительности hot-path до/после на реалистичных данных.

Проверки: gofmt, go test ./..., go test -race ./..., go vet ./..., go build .; отчёт о замере в result.

<!-- tasking-decompose:fingerprint=5eefa8323407f367cbed2aed96c1d8ff0863977dc44cb6deae777e2216d579d4:index=0 -->
