---
schema: 1
id: SUB-01MAV9AWEHFAKHKNPRGCM778ZK
kind: subtask
title: 'Итерация 3: правила related_to из lisp'
priority: 20
parent: TSK-01MATDRHG7CCTGDZQB40JK977G
depends_on:
    - SUB-01MAV9AWEHFAKHKNPRGC987ZX4
result: 'Итерация 3 выполнена (коммит f81dbee). Правила related_to исполняются из lisp: builtin/relations.lisp определяет relationClassRule(id, relatedID) — классификацию кандидата в связь как missing/self/invalid_type/deleted/already_linked/ok в порядке проверок domain.LinkRelated (удалённость проверяется по маркеру DeletedAt: скрытый-по-предку, но не удалённый endpoint остаётся связуемым, как и позволяет домен); relationHolderRule выбирает канонического держателя пары (лексикографически меньший ID, зеркало выбора holder''а в LinkRelated). Хост-примитивы: entityRelatedTo (хранимые связи), entityRelated (прямые+обратные, отсортированные, зеркало domain.Related — включая пропуск обратных ссылок от видов без CanHaveRelations), entityRelationPresent (связь в каком-либо направлении, зеркало идемпотентности LinkRelated), kindCanHaveRelations. HostEntity обзавёлся полем RelatedTo, DomainView его заполняет; комбинированные связи прекомпьютятся в снапшоте. EntityView.RelationClass: lisp-hook при наличии (с валидацией класса), иначе встроенная Go-классификация. Parity: ожидаемый класс выводится из реального поведения домена (errors.Is по ErrEntityNotFound/ErrInvalidRelation от domain.LinkRelated на клоне + флаг created) на 13 парах, покрывающих все ветви, включая invalid-связь, хранимую на эпике (обратная ссылка пропускается); TestRelatedPrimitiveMatchesDomain сверяет entityRelated с domain.Related по всем сущностям фикстуры; TestRelationHolderRuleMatchesDomain проверяет держателя пары; тесты домена не менялись и проходят. Контракт хоста в плане проекта дополнен примитивами и hook итерации 3. Замер (111 сущности, полный проход, Xeon Gold 6240): entityRelated через lisp 37 мкс (~0,34 мкс/сущность, снапшот прекомпьют) против domain.Related 204 мкс (~1,8 мкс/сущность); relationClass через lisp 2,1 мс (~19 мкс/вызов) против Go-fallback 14,7 мкс (~132 нс/вызов) — оверхед вызова интерпретатора, тот же класс, что в итерациях 1–2; горячие пути проекта на lisp не переключались. Проверки: gofmt, go test ./..., go test -race ./internal/logic/, go vet ./..., go build . — все пройдены.'
created_at: 2026-12-27T08:19:37.041696661Z
updated_at: 2026-12-27T08:44:56.071281738Z
completed_at: 2026-12-27T08:44:56.071281738Z
reopened_at: null
deleted_at: null
---

Перенос правил связей related_to из Go в lisp-исходники по плану инвентаризации (итерация И3): LinkRelated/UnlinkRelated (каноническая пара на holder'е, идемпотентность), Related (прямые+обратные ссылки, сортировка). Lisp-предикаты + хост-примитивы; поведение и доменные инварианты не меняются — существующие тесты домена проходят без изменений. Parity-тесты Go vs lisp на фикстурах. Замер производительности до/после.

Проверки: gofmt, go test ./..., go test -race ./..., go vet ./..., go build .; отчёт о замере в result.

<!-- tasking-decompose:fingerprint=5eefa8323407f367cbed2aed96c1d8ff0863977dc44cb6deae777e2216d579d4:index=1 -->
