---
schema: 1
id: TSK-01MA4RB3K7JZHR92AGW4MSBR05
kind: task
title: Создание baseline из UX-отчёта
priority: 500
parent: STO-01MA4R6GAKG3XFHEJD1H62EJ9Y
result: 'Коммит c86ad1b: Insert на группе Baselines в UX-браузере открывает создание baseline из отчёта (internal/tui/ux_baseline_create.go): выбор завершённого отчёта из XDG runs (ux.Store.ListReports: zip + legacy dirs, сортировка newest-first, битые записи с ошибкой в конце), фильтр по id/persona/scenario, read-only превью (identity, versions, дата, goal, end reason, snapshots, метрики, summary, criteria, findings, evidence), поле stable name, чекбокс copy_snapshots (клавиша c), подтверждение Save модалкой. Сервис CreateUXBaseline (internal/service/ux.go): отклоняет существующее имя (UXBaselineExistsError), незавершённые отчёты end_reason != finished (UXReportUnfinishedError), несовместимые — битый отчёт или отсутствующая persona/scenario в проекте (UXBaselineSourceError); атомарная запись через BaselineStore/WriteManagedResourceBatch, исходный отчёт и evidence не изменяются. SaveUXBaseline (MCP) сохранён идемпотентным. l10n: 18 ключей во всех 9 локалях через localetl, validate пройден. Тесты: ux ListReports (порядок/битые/пропуск lock+backup), service create (успех/дубль/незавершённый/несовместимый/опасное имя), TUI (список+превью+save+обновление браузера, ошибки валидации, фильтр, Insert-вход, broken-отчёт). go test ./..., -race, vet, build, coverage 83.3%.'
created_at: 2026-12-18T14:19:21.063425521Z
updated_at: 2026-12-23T09:03:54.978548295Z
completed_at: 2026-12-23T09:03:54.978548295Z
reopened_at: null
deleted_at: null
---

Добавить выбор завершённого report из XDG Store, stable name и `copy_snapshots`, предпросмотр source/versions/criteria/findings и подтверждение Save. Использовать существующий BaselineStore/сервисный путь, отклонять незавершённые или несовместимые отчёты и дубликаты имён, не изменяя исходный report и его evidence.
