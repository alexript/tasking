---
schema: 1
id: TSK-01MA0JZ2CA1ZZAYVC6PXPQM9R9
kind: task
title: Добавить валидацию kinds/states в tasking_search
priority: 35
parent: STO-01MA0JXYX8H8JYAJ7WDHGSBN4H
created_at: 2026-12-16T23:28:25.9941749Z
updated_at: 2026-12-17T10:21:45.696898961Z
completed_at: 2026-12-17T10:21:45.696898961Z
deleted_at: null
---

PLAN 7.3: ошибки валидации возвращаются структурированно. internal/mcpserver/read_tools.go:24-25 объявляет Kinds []domain.Kind и States []domain.State без enum-ограничения в схеме; query/filter.go:49-58 не валидирует значения — {"kinds":["epc"]} вернёт пустой результат вместо структурированной ошибки. Для сравнения pick_work валидирует kinds (service/work.go:57-61). Добавить enum-аннотации или явную валидацию с кодом и списком допустимых значений; e2e-тест на неизвестные kinds/states.
