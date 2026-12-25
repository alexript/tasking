---
schema: 1
id: BUG-01MAQP3ACQ4Q6FVFEBRG89HEP9
kind: bug
title: 'Поиск: в форме фильтров нет контрола лимита результатов (limited_preview невыполним)'
priority: 10
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
created_at: 2026-12-25T22:45:42.935291863Z
updated_at: 2026-12-25T22:45:42.935291863Z
completed_at: null
reopened_at: null
deleted_at: null
---

Найдено в UX-сценарии search-group-sort (report RPT-01MAQMK39C0K25R1R137WNSX9P, 120x40, en-US).

Критерий limited_preview сценария предполагает установку лимита количества результатов поиска, однако в форме «Filters and view» страницы поиска такого контрола нет: видимые поля — Kind, State, Parent ID, Min/Max priority, Created from/to, Updated from/to, Completed from/to, Group, Sort, Descending, Include deleted. Клик по свободным строкам формы (шаг 72) скрытый контрол не выявил. Возможно, поле Limit не реализовано или скрыто за пределами высоты формы без индикации прокрутки. Критерий limited_preview оказался невыполним; заодно проверить, есть ли вообще ограничение результатов в search API/TUI.
