---
schema: 1
id: TSK-01MA4RMWCWXM64R4GK76ZYC5V0
kind: task
title: Фильтры и ранжирование похожих кандидатов
priority: 200
parent: STO-01MA4RJTZ9EQ1N22NKQHZVTF7V
result: 'Реализовано (коммит af887f2). internal/query/similar.go: SimilarOptions{Limit (default 10 при <=0), MinScore (clamp [0,1]), Kinds (пусто → task/subtask/bug; запрошенные пересекаются с CanHaveRelations — story/epic отбрасываются), AncestorID (потомки через проход родителей с защитой от циклов; неизвестный ID → пустой список), IncludeDone/IncludeDeleted (по умолчанию false — done по index.ByState, deleted по DeletedAt)}. SimilarCandidates(index, source, options): исключает исходный ID, документ собирается из Title/Description/Result/Kind/ParentID и симметричных related (index.Relations), score через ScoreSimilarity, AlreadyRelated по вхождению кандидата в related-набор источника. Сортировка: score desc → priority asc (меньше = выше) → CreatedAt asc → ID asc; отсечение после limit. Service.SimilarCandidates(id, options) через s.index под RLock, ErrEntityNotFound для отсутствующей исходной сущности. Тесты: query (defaults/kinds/ancestor/done/deleted/min_score/tie-break/already-related/determinism) и service (сквозной сценарий с LinkRelated и Complete, ошибка отсутствующей сущности). План-документ дополнен. Проверки: gofmt, go test ./..., race (query/service), vet, build, покрытие 82.8%.'
created_at: 2026-12-18T14:24:41.37273932Z
updated_at: 2026-12-21T14:30:53.900223375Z
completed_at: 2026-12-21T14:30:53.900223375Z
reopened_at: null
deleted_at: null
---

Добавить `limit`, `min_score`, `kinds`, `ancestor_id`, `include_done`, `include_deleted` с безопасными defaults. Исключить исходный ID и unsupported kinds, помечать уже связанные кандидаты; сортировать по убыванию score, затем priority/created_at/ID по зафиксированным правилам. Повторный запрос при неизменных данных даёт тот же список и reasons.
