---
schema: 1
id: TSK-01MAVE2RPHPFJ8AQRBTFQGSBG5
kind: task
title: Неблокируемость TUI при исполнении логики
priority: 30
parent: STO-01MARJ6FFNYNDGMANQS2RSTRZK
depends_on:
    - TSK-01MAVE2RCN964H0221F8SBMVT5
result: 'Неблокируемость TUI реализована (коммит f9ce48d). Перезагрузка слоёв (LogicSourcesScreen.Reload) выполняется в отдельной goroutine: бесконечный цикл или зависший вызов сжигает лимит исполнения внутри перезагрузки, интерфейс не ждёт; отчёт применяется через UI update queue по завершении, мутации примитивов остаются в UI event loop. Тест TestLogicReloadAppliesThroughTheUpdateQueue фиксирует проход через update queue; существующие тесты переведены на reloadAndWait. Сервисный контракт закреплён тестом TestReloadLogicBoundedByExecutionLimits (перезагрузка с непрерывающейся топ-уровневой рекурсией ограничена таймаутом, load issue с файлом; после исправления журнал чист, определение вычисляется — приложение продолжает работу). Документация CallLogicHook: лимит ограничивает ожидание, интерфейсный код вызывает hook вне UI event loop. Проверки: go test ./..., race (tui/service), vet, build — зелёные. Зависимость TSK-01MAVE2RCN964H0221F8SBMVT5 выполнена в этом же раунде (2bc79ac).'
created_at: 2026-12-27T09:42:33.937035495Z
updated_at: 2026-12-27T17:30:03.302128218Z
completed_at: 2026-12-27T17:30:03.302128218Z
reopened_at: null
deleted_at: null
---

TUI не блокируется исполнением логики: оценка не выполняется в UI event loop дольше лимита; бесконечный цикл или зависший вызов в пользовательском исходнике не вешает интерфейс. Часть истории STO-01MARJ6FFNYNDGMANQS2RSTRZK.
