---
schema: 1
id: TSK-01MAVE63EZKTBW7VZPSVFMMQX5
kind: task
title: 'CLI: tasking logic show для файла или определения'
priority: 20
parent: STO-01MARJ794DH6S2H1ZVM5QBPK2E
depends_on:
    - TSK-01MAVE635CFHM32N637PCCEPJV
result: CLI `tasking logic show <file-or-definition>` реализован (коммит 0ad6d27). Для .lisp аргумента выводятся все одноимённые исходники в детерминированном порядке слоёв; для определения — содержимое файла только из winning origin с layer, file, kind и line. Парсер CLI теперь возвращает аргумент команды отдельно, поддерживает --root после подкоманды show, отклоняет пропущенный/лишний аргумент и неизвестную цель с кодом 1 и локализованной подсказкой. Тесты покрывают одинаковые имена файлов, personal override readinessRule, project definition, ошибки и детерминированную маршрутизацию через существующий application service. Дополнительно выполнен сквозной сценарий собранного бинарника на временном проекте для readinessRule и readiness.lisp. Документация quick-start/business-logic и справка обновлены, localetl validate зелёный. Проверки go test ./..., go test -race ./..., go vet ./..., go build . прошли.
created_at: 2026-12-27T09:44:23.263318924Z
updated_at: 2026-12-27T19:32:18.56299536Z
completed_at: 2026-12-27T19:32:18.56299536Z
reopened_at: null
deleted_at: null
---

`tasking logic show <файл или определение>`: вывод исходника с указанием слоя; человекочитаемый вывод. Часть истории STO-01MARJ794DH6S2H1ZVM5QBPK2E.
