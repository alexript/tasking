---
schema: 1
id: BUG-01MAJCBG7471TZZSM980NRM9ZJ
kind: bug
title: Декомпозиция не поддерживает сложные subtask
priority: 510
parent: TSK-01MA4VC5EJEM89M1HAYR5C29CB
result: 'Реализовано, коммит 146e19e. tasking_plan_decomposition принимает активные childless subtask: черновики планируются как sibling-subtasks родительской задачи, план предупреждает о создании siblings и о закрытии источника; subtask с активными детьми, done/deleted и прочие kinds отклоняются. Новый service-метод DecomposeSubtaskBatch в одной транзакции создаёт sibling-subtasks под родительской задачей (dedup-маркеры сверяются с её детьми, как в CreateSubtaskBatch) и закрывает исходный subtask с резолюцией: по умолчанию «Decomposed», переопределяется параметром source_result; родительская задача автоматически завершается, когда все оставшиеся дети done. Незавершённые зависимости, пустой список черновиков, устаревшая версия источника и «тяжёлые» subtask отклоняют операцию до первой записи. tasking_decompose_task маршрутизирует по kind: для subtask expected_version якорится на источник, в ответе source отделён от parent. Тесты: query (планирование sibling, валидация состояний), service (создание+закрытие, кастомная резолюция, идемпотентность no-op, авто-завершение родителя, blocked/done/kind/пустые drafts, отсутствие записей при ошибках), mcpserver (планирование и применение через реальный MCP-сеанс, source/parent в ответе). Проверки: gofmt, go vet, go build, go test ./..., go test -race ./..., coverage 83.6% (минимум 60%) — успешно. README обновлён.'
created_at: 2026-12-23T21:19:13.124395Z
updated_at: 2026-12-24T08:58:06.447872627Z
completed_at: 2026-12-24T08:58:06.447872627Z
reopened_at: null
deleted_at: null
---

При выборе готовой SUB-01MAHA7WW39NQDTANT0BRGZM2E через tasking_pick_work попытка вызвать tasking_plan_decomposition для разбиения на атомарные части завершилась ошибкой invalid_argument: decomposition planning applies only to tasks, got kind "subtask". При этом workflow требует декомпозировать любую трудоёмкую выбранную задачу, включая subtask. Это блокирует штатную декомпозицию выбранной работы и вынуждает вручную создавать sibling-subtasks и сужать описание исходной сущности. Нужно поддержать планирование/применение декомпозиции для subtask либо предоставить явный штатный сценарий разбиения subtask на sibling-сущности без дублирования.

Логика: subtask не должен иметь подсущностей. При необходимости декомпозиции subtask нужно создавать subtask-и к задаче, к которой был создан декомпозируемый subtask. После декомпозиции, рабиваемый subtask нужно закрыть с резолюцией "декомпозирован".
