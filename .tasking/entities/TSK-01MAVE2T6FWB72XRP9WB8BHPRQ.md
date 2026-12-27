---
schema: 1
id: TSK-01MAVE2T6FWB72XRP9WB8BHPRQ
kind: task
title: Экран диагностики ошибок логики в TUI
priority: 20
parent: STO-01MARJ6FX78J0433WQNB3PEFAW
depends_on:
    - TSK-01MAVE2STTQSF5XPV596R6PM8K
result: 'Экран диагностики логики реализован (коммит 9359118). Из списка исходников по d открывается таблица единого service-журнала с severity, category, layer, source, position и message; отображаются load и runtime записи, ошибки и предупреждения получают semantic colors. Клавиша f циклически переключает фильтр all → builtin → personal → project (runtime без слоя виден только в all), r перезагружает слои вне UI event loop и обновляет таблицу, пустое состояние локализовано, Esc возвращает к исходникам. Добавлены строки для всех 9 локалей через localetl, validate зелёный. SimulationScreen-тесты проверяют реальные ошибки двух слоёв и runtime hook, фильтры, перезагрузку после исправления и warning. Документация обновлена. Дополнительно зарегистрирован и исправлен блокирующий race-баг BUG-01MAWCHAJ177VHAQ5S0D4M3TN9 (коммит d89f5e9): тайминги существующего reload-теста стабилизированы. Проверки go test ./..., go test -race ./..., go vet ./..., go build . прошли.'
created_at: 2026-12-27T09:42:35.471742675Z
updated_at: 2026-12-27T18:40:41.958464289Z
completed_at: 2026-12-27T18:40:22.461069897Z
reopened_at: null
deleted_at: null
---

Экран/панель диагностики логики в TUI: список ошибок и предупреждений загрузки слоёв и исполнения hook-точек, фильтрация по слою, обновление после перезагрузки слоёв. Часть истории STO-01MARJ6FX78J0433WQNB3PEFAW.
