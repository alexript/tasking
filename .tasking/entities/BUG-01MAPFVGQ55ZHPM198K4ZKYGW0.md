---
schema: 1
id: BUG-01MAPFVGQ55ZHPM198K4ZKYGW0
kind: bug
title: Enter в search.query не открывает результат, а уводит фокус в фильтры
priority: 10
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: |-
    Исправлено в internal/tui/search.go: input capture экрана поиска теперь при Enter в search.query и непустом списке результатов открывает верхний результат (openTopResult — минимальная строка из rowResults → OpenRow → selectNode в main tree). При пустом списке сохранён прежний fallback — фокус в форму фильтров.

    Тест: TestSearchEnterFromQueryOpensTopResult (internal/tui/search_test.go) — SimulationScreen, реальный event loop: запрос «Task» → Enter → экран поиска закрыт, выбрана сущность задачи; затем запрос без совпадений → Enter → фокус переходит к фильтрам (fallback).

    Проверки: gofmt, go vet ./..., go build ., go test ./... -count=1, go test -race ./internal/tui/ — зелёные. Коммит ebd055b.
created_at: 2026-12-25T11:37:21.381960853Z
updated_at: 2026-12-25T12:47:44.516137582Z
completed_at: 2026-12-25T12:47:44.516137582Z
reopened_at: null
deleted_at: null
---

## Проблема

В UX-сессии find-and-edit-task (отчёт будет RPT по сессии UXS-01MAPFJKJ9RV0FJV37M56WPQHG, находка FND-000001) выявлено: Enter в поле поиска search.query с одним видимым совпадением не открывает результат в дереве, а переводит фокус в форму фильтров (focus_control_id: search.query → search.filters). Статус-бар при этом обещает «Enter open». Воспроизведено 2/2 с чистым фокусом query. Критерий сценария query_enter_opens_result (регрессионная защита RPT-01MA4PDJX9AS00VVAQ5FJ0RACX) не выполняется.

## Критерий сценария

query_enter_opens_result: «Enter directly from search.query opens the matching existing task in the main tree».

## Влияние

Клавиатурный быстрый путь «набрал запрос → Enter → сущность» сломан: пользователь попадает в форму фильтров. Обещанный биндинг не работает из поля запроса.

## Направление исправления

Подключить done-функцию поля запроса (или input capture экрана поиска) так, чтобы Enter при непустом списке результатов открывал верхний результат в main tree, а не уводил фокус в фильтры. Добавить SimulationScreen-тест на Enter из search.query.

## Ссылки

- Находка: FND-000001, сессия UXS-01MAPFJKJ9RV0FJV37M56WPQHG, evidence screen-step-000008-after
- Охраняемый отчёт: RPT-01MA4PDJX9AS00VVAQ5FJ0RACX
