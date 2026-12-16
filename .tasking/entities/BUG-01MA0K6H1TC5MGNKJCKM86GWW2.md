---
schema: 1
id: BUG-01MA0K6H1TC5MGNKJCKM86GWW2
kind: bug
title: Байтовые смещения fuzzy используются как руновые индексы
priority: 10
parent: TSK-01MA0JVF43N82MJAACPAX7BZ02
created_at: 2026-12-16T23:32:30.3943515Z
updated_at: 2026-12-16T23:32:30.3943515Z
completed_at: null
deleted_at: null
---

Подсветка fuzzy-совпадений смещена для кириллицы. sahilm/fuzzy v0.1.1 возвращает байтовые смещения (fuzzy.go библиотеки: цикл len(data.String(i)), matchedIndex = j; кириллица = 2 байта/руна). query/fuzzy.go:63 сохраняет их как Highlights; tui/search.go:298-300 применяет как руновые индексы к []rune(Title). Пример: «Поиск задачи», запрос «поиск» → байтовые [0 2 4 6 8] подсвечивают руны 0,2,4,6,8 (П,и,к,а,д) вместо П,о,и,с,к. Путь точного ID (fuzzy.go:105-111) даёт руновые индексы — контракт Highlights противоречив. MCP read_tools.go:45,198 отдаёт те же позиции агентам. Тест fuzzy_test.go:22 проверяет только длину. Библиотечный штраф len(matched)-len(data) тоже байтовый — русские названия занижены в ранжировании одного поля.
