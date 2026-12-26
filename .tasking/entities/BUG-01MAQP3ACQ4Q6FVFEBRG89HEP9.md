---
schema: 1
id: BUG-01MAQP3ACQ4Q6FVFEBRG89HEP9
kind: bug
title: 'Поиск: в форме фильтров нет контрола лимита результатов (limited_preview невыполним)'
priority: 10
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: |-
    Контрол лимита добавлен в форму «Filters and view» страницы поиска (internal/tui/search.go):
    - Новое поле «Search limit: » (l10n-ключ tui.search_limit уже существовал во всех локалях), инициализируется значением конфигурации search.limit.
    - Пустое поле = fallback на конфигурацию; отрицательное/нечисловое значение показывает ошибку error.search_limit вместо результатов; изменение поля применяет лимит вживую.
    - Поле размещено последним (после Include deleted), поэтому позиции всех существующих фильтров и записанные UX-действия не изменились — baseline search-group-sort реплеится против нового бинарника 15/15 без диффов (проверено tasking_ux_replay, RPT-01MARJSPK7Z860DVEVA9VZ15J9).
    - Навигация: Tab из Query проходит через все поля до Search limit, следующий Tab переключает на таблицу Results (input-capture обновлён).

    Тесты: новый TestSearchScreenLimitFilter (лимит 1, отрицательное, нечисловое, очистка); TestSearchKeyboardNavigationRealEventLoop расширен полем limit. go test ./... — зелёные; go test -race — только пресуществующая гонка BUG-01MAQ7F97ESREEPTJA8EWE0CN1; go vet, go build — ок. Коммит a0de09d.

    Проверка через UX (сессия UXS-01MARJV7YC89B9HXSSJFK2RER5, отчёт RPT-01MARJV7YC89B9HXSSJFK2RER5): значения 100 → 1 → (пусто) → 3 вживую меняют число результатов (1/6/3 строк), Preview всегда описывает первый результат — критерий limited_preview теперь выполним. Baseline перезаписывать не потребовалось (регрессионный детектор подтверждает отсутствие диффов).
created_at: 2026-12-25T22:45:42.935291863Z
updated_at: 2026-12-26T07:19:11.268244068Z
completed_at: 2026-12-26T07:19:11.268244068Z
reopened_at: null
deleted_at: null
---

Найдено в UX-сценарии search-group-sort (report RPT-01MAQMK39C0K25R1R137WNSX9P, 120x40, en-US).

Критерий limited_preview сценария предполагает установку лимита количества результатов поиска, однако в форме «Filters and view» страницы поиска такого контрола нет: видимые поля — Kind, State, Parent ID, Min/Max priority, Created from/to, Updated from/to, Completed from/to, Group, Sort, Descending, Include deleted. Клик по свободным строкам формы (шаг 72) скрытый контрол не выявил. Возможно, поле Limit не реализовано или скрыто за пределами высоты формы без индикации прокрутки. Критерий limited_preview оказался невыполним; заодно проверить, есть ли вообще ограничение результатов в search API/TUI.
