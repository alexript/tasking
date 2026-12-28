---
schema: 1
id: SUB-01MAXE27142JQWYV65WMGJHSZG
kind: subtask
title: Реализовать ограниченную историю переходов логики
priority: 40
parent: TSK-01MAVE674J8TDCNMZXD9EYKA33
result: 'Добавлены logicNavigationLocation и logicNavigationHistory в LogicSourcesScreen: до 32 мест с page/layer/file/line/detail, current index, record/back/forward. Повтор текущего места — no-op и сохраняет forward; новый переход после Back обрезает forward; при переполнении старейшие места отбрасываются. Unit-тесты покрывают пустую историю, дубликаты, back/forward, ветвление, лимит 2 и default limit 32. go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84,6%. Коммит a3d9695.'
created_at: 2026-12-28T04:20:44.708595391Z
updated_at: 2026-12-28T04:29:09.561537863Z
completed_at: 2026-12-28T04:29:09.561537863Z
reopened_at: null
deleted_at: null
---

Добавить модель истории мест просмотра/редактора/справочника/диагностики в LogicSourcesScreen: запись переходов, back/forward, очистка forward при новом переходе, ограничение глубины и отсутствие дубликатов текущего места; unit-тесты модели.

<!-- tasking-decompose:fingerprint=33a29ae8ff3ef184d348e7ac3df283a9f3714e42c1ae8ed8b537aea53a5fb8a5:index=0 -->
