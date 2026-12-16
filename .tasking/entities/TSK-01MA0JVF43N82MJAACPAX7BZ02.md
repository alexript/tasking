---
schema: 1
id: TSK-01MA0JVF43N82MJAACPAX7BZ02
kind: task
title: Исправить байтовые индексы подсветки fuzzy для кириллицы
priority: 10
parent: STO-01MA0JRCCKE9NTVJF31G5STZBP
created_at: 2026-12-16T23:26:27.9717686Z
updated_at: 2026-12-16T23:26:27.9717686Z
completed_at: null
deleted_at: null
---

Подсветка fuzzy-совпадений для кириллицы смещена: query/fuzzy.go:63 пробрасывает байтовые смещения sahilm/fuzzy как руновые. Требуется конверсия в адаптере internal/query, единый контракт карты Highlights, тест на кириллицу с конкретными индексами и учёт байтового штрафа библиотеки при ранжировании. Полное доказательство в дочернем баге.
