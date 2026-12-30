---
schema: 1
id: TSK-01MAVE0TP8F5M7J5M370F9E9QF
kind: task
title: Read-only просмотр файла с подсветкой и подхватом изменений
priority: 30
parent: STO-01MAPSTYCTTXVT8NHC5VM19Z0E
depends_on:
    - TSK-01MAVE0T6A0N4AQD6AFN26KPPH
result: 'Исправлен read-only viewer: содержимое теперь проходит highlightLisp с semantic colors активной темы. Refresh обновляет clean open buffers из LogicSources и перерисовывает активный viewer/чистый editor в UI event loop, сохраняя dirty edits. Добавлены тесты тематической подсветки и внешнего изменения через reloadAndWait; docs/business-logic.md описывает обновление буферов. Коммит 6af374f (`fix(tui): refresh highlighted logic viewer`). Полные go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84.6%.'
created_at: 2026-12-27T09:41:30.44067778Z
updated_at: 2026-12-30T13:02:16.588948463Z
completed_at: 2026-12-30T13:02:16.588948463Z
reopened_at: 2026-12-28T08:16:49.908528817Z
deleted_at: null
---

Read-only просмотр содержимого файла с подсветкой синтаксиса. Правка выполняется в отдельном редакторе. Внешние изменения файлов подхватываются по refresh без перезапуска, содержимое обновляется через UI event loop. Часть истории STO-01MAPSTYCTTXVT8NHC5VM19Z0E.
