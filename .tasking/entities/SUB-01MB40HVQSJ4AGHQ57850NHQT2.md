---
schema: 1
id: SUB-01MB40HVQSJ4AGHQ57850NHQT2
kind: subtask
title: Сопоставление expected в UX-критериях должно игнорировать tview-стилевые теги
priority: 20
parent: TSK-01MB12XTQVZ7E9VKVX0SX0C1JN
created_at: 2026-12-30T17:39:18.393980316Z
updated_at: 2026-12-30T17:39:18.393980316Z
completed_at: null
reopened_at: null
deleted_at: null
---

Корневая причина провала критерия `preview_follows_result` сценария `find-and-edit-task` (проверена на root-отчёте `RPT-01MAPFJKJ9RV0FJV37M56WPQHG`, шаги 2/5/13): `EvaluateCriterionAt` (`internal/ux/report.go`) сравнивает `expected` с `control.Value`/`control.Text` через `containsCompact` → `CompactText`, который удаляет только пробельные символы, но НЕ tview-стилевые теги. В preview Markdown-описания и fuzzy-подсветка разрывают слова тегами вида `The [#008080]t[-][#008080]a[-][#008080]s[-][#008080]k[-] used by...` и `[#000000:]...` — простая фраза `The task used by the fuzzy-search scenario.` не находится. Проверено в Python: после снятия `[...]`-тегов и пробелов ожидаемая фраза находится на всех этих шагах. Исправить в `internal/ux` сопоставление текста критериев (чтобы `containsCompact`/`CompactText` игнорировал tview inline-теги цветов/стилей — например через общий с `comparableControlText` механизм, не забывая про `[-]`/`[::-]`/`[#hex:]` формы; оценить безопасность для литеральных скобок в заголовках или сделать снятие тегов в `EvaluateCriterionAt` для `Value`/`Text`/снимка), добавить unit-тесты `EvaluateCriterionAt`/`containsCompact` с `Value` preview с разрывающими слова тегами (и отсутствием регрессии для обычного текста). Стандартные `gofmt`, `go test ./...` (и затронутые пакеты под `-race`), `go vet`, `go build .` проходят, код и тесты закоммичены.

<!-- tasking-decompose:fingerprint=b85a0f6d7fb17236268c24306574782be63c86a0818fc34634078291ef205517:index=0 -->
