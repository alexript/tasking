---
schema: 1
id: TSK-01MAVE635CFHM32N637PCCEPJV
kind: task
title: 'CLI: tasking logic list со слоями и происхождением'
priority: 10
parent: STO-01MARJ794DH6S2H1ZVM5QBPK2E
result: 'CLI `tasking logic list` реализован (коммит bcc76d5). Service: новый метод LogicDefinitions() — определения всех слоёв в порядке загрузки (builtin → personal → project, файлы по имени, порядок в файле) с пометкой Winner: последнее вхождение выигрывает имя (верхний слой переопределяет нижний). CLI: команда `tasking logic list` выводит слои, файлы, определения (kind, имя, строка) и происхождение: выигравшее определение без пометок, проигравшее — `[overridden by <layer>/<file>:<line>]`; вывод детерминированный и locale-independent; проблемы чтения каталогов слоя выводятся в конце как `issue:`. Поддержка --root наравне с другими командами (до и после подкоманды); неизвестная подкоманда отклоняется ошибкой unknown command "logic <sub>"; голый `tasking logic` печатает usage. Строка usage cli.command_logic добавлена через localetl во все 9 локалей (ru-RU переведена), validate OK. Тесты: service (порядок загрузки, Winner, номера строк) и CLI (слоистый вывод, override-origin, детерминизм, --root после подкоманды, неизвестная подкоманда, issue нечитаемого слоя). Проверки: go test ./..., race (cli/service/logic), vet, build — все зелёные; вручную проверено на реальном проекте.'
created_at: 2026-12-27T09:44:22.956233844Z
updated_at: 2026-12-27T13:40:54.835064809Z
completed_at: 2026-12-27T13:40:54.835064809Z
reopened_at: null
deleted_at: null
---

`tasking logic list`: слои, файлы, определения и их происхождение (какой слой выиграл); детерминированный порядок вывода; поддержка --root наравне с другими командами. Часть истории STO-01MARJ794DH6S2H1ZVM5QBPK2E.
