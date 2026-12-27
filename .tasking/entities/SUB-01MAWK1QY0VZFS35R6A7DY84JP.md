---
schema: 1
id: SUB-01MAWK1QY0VZFS35R6A7DY84JP
kind: subtask
title: Сервис diff файлов и определений между слоями
priority: 20
parent: TSK-01MAVE4CZZE0XE5FSFTYVMN83S
result: 'Добавлены Service.DiffLogicSource и DiffLogicDefinition с отчётом Left/Right, Exists, Content, Equal и детерминированными Lines (context/added/removed, номера old/new). Diff использует LCS с bounded fallback и поддерживает все пары разных слоёв; отсутствующие файлы/определения представлены пустой стороной без ошибки. Для определений выбирается последний origin в load order, logic.DefinitionContent извлекает полную форму с учётом скобок в строках и комментариях. Тесты покрывают изменения, идентичные/отсутствующие стороны, разные файлы одного имени определения и invalid targets. Коммит 3e7f5c3 (`feat(service): diff logic files and definitions`). Полные go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84.6%.'
created_at: 2026-12-27T20:28:37.696240846Z
updated_at: 2026-12-27T21:03:08.491964463Z
completed_at: 2026-12-27T21:03:08.491964463Z
reopened_at: null
deleted_at: null
---

Добавить в application service детерминированное текстовое сравнение выбранного файла или отдельного определения для base↔personal, base↔project и personal↔project, с обработкой отсутствующих сторон и тестами.

<!-- tasking-decompose:fingerprint=37e7f675b383b0ff24e04b62a39e75643aceb7a6c76842e24ef0f686bc03fbd5:index=0 -->
