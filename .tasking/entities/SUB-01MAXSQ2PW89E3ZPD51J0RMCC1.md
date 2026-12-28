---
schema: 1
id: SUB-01MAXSQ2PW89E3ZPD51J0RMCC1
kind: subtask
title: Переименование файлов в TUI с подтверждением
priority: 40
parent: TSK-01MAVE74AK0TZ1QD5043FKRC7G
depends_on:
    - SUB-01MAXSQ2PW89E3ZPD51EK58A69
result: 'Добавлена TUI-команда `R` в списке logic sources для personal/project. Форма предлагает текущее имя, дописывает `.lisp`, валидирует пустое имя и открывает отдельное модальное подтверждение с Cancel по умолчанию; Esc отменяет подтверждение или форму без записи. После подтверждения вызывается Service.RenameLogicSource, список обновляется с выбором нового имени, открытый buffer переkey''ивается с сохранением dirty content/savedContent/позиции и session state. Built-in отклоняется с локализованной ошибкой. Добавлены action/mode/form/confirmation/status локализации для 9 локалей через localetl, validate и placeholder-format tests проходят. TUI-тесты через tcell.SimulationScreen покрывают personal и project, клавиши, отмену, отсутствие записи до подтверждения, dirty buffer, conflict без перезаписи, required name и built-in. Коммит ec04fe4 (`feat(tui): rename logic sources with confirmation`). Полные go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84.6%. Docs/tape/GIF относятся к следующей общей подзадаче после TUI delete.'
created_at: 2026-12-28T07:44:22.748139524Z
updated_at: 2026-12-28T08:34:15.759992123Z
completed_at: 2026-12-28T08:34:15.759992123Z
reopened_at: null
deleted_at: null
---

Добавить команду переименования из списка источников с формой имени и подтверждением, локализацию, горячие клавиши и тесты через tcell.SimulationScreen. Встроенные файлы неизменяемы.

<!-- tasking-decompose:fingerprint=77db13759717be7d8d4fa343e74c35a56b7bf5ce82bd9270c161a0f43abb3544:index=2 -->
