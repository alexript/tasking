---
schema: 1
id: TSK-01MAVE2STTQSF5XPV596R6PM8K
kind: task
title: Журнал диагностики логики в application service
priority: 10
parent: STO-01MARJ6FX78J0433WQNB3PEFAW
result: 'Журнал диагностики логики реализован в общем application service (коммит 15f8466). Код: internal/service/logic_diagnostics.go — единый журнал LogicDiagnostic{Severity, Category, Layer, File, Position, Definition, Message}; категории load (ошибки загрузки слоёв: слой builtin/personal/project, файл, позиция, причина) и runtime (ошибки исполнения hook-точек с именем определения и позицией интерпретатора). Service держит ленивый logic.Reloader (лимиты из Config.LogicLimits(), ленивая инициализация — Open не читает слои; лимиты валидируются в Open). API: LogicDiagnostics() (нагрузка + runtime в детерминированном порядке — TUI/CLI/MCP читают один источник), ReloadLogic() (пересборка движка, замена load-записей, сброс runtime), CallLogicHook(function, args...) — оценка hook на свежем снапшоте сущностей (DomainView + RegisterEntityPrimitives) с записью runtime-ошибок, включая срабатывание лимитов (LimitError); undefined-функция — ошибка вызывающего без записи в журнал (fallback-семантика hook). Исчерпанный лимитом движок: экспортирован Engine.Tainted(), повторные вызовы отказывают без мутаций движка до ReloadLogic. Runtime-записи ограничены 200 (старшие отбрасываются). SaveLogicSource и CopyLogicSourceToPersonal перезагружают журнал, чтобы правки редактора сразу были видны в диагностике. Ограничение: позиции runtime-ошибок — смещения инструкций zygomys в __main, надёжного сопоставления с файлом нет (проверено прототипом на zygomys v9.6.4); файл/слой заполняются только для load-записей. Тесты logic_diagnostics_test.go: чистые слои, битый файл проекта, порядок загрузки, нечитаемый каталог personal, успешный вызов hook без записи, запись runtime-ошибки, undefined-вне-журнала, ReloadLogic очищает runtime и чинит load, превышение лимита шагов taint''ит движок до reload, кап 200 записей, обновление журнала после Save. Проверки: gofmt, go test ./..., go test -race ./..., go vet ./..., go build ., coverage 84.2% (мин. 60) — все пройдены.'
created_at: 2026-12-27T09:42:35.098659419Z
updated_at: 2026-12-27T12:36:32.199609159Z
completed_at: 2026-12-27T12:36:32.199609159Z
reopened_at: null
deleted_at: null
---

Журнал диагностики в общем application service: ошибки и предупреждения загрузки слоёв и исполнения hook-точек (файл, слой base/personal/project, строка/позиция, причина). TUI, CLI и MCP показывают одно и то же; ошибки времени исполнения, включая срабатывание лимитов, попадают в тот же журнал с именем определения и позицией. Часть истории STO-01MARJ6FX78J0433WQNB3PEFAW.
