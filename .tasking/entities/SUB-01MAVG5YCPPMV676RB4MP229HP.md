---
schema: 1
id: SUB-01MAVG5YCPPMV676RB4MP229HP
kind: subtask
title: Сервисный API списка исходников логики по слоям
priority: 10
parent: TSK-01MAVE0ST5TTZSTPDFATADZHHK
created_at: 2026-12-27T10:19:15.22236067Z
updated_at: 2026-12-27T10:19:15.22236067Z
completed_at: null
reopened_at: null
deleted_at: null
---

Read-only API общего application service для экрана списка исходников логики: файлы всех трёх слоёв (base/personal/project) с содержимым или метаданными, детерминированный порядок (слои от base к project, файлы по имени внутри слоя), отсутствующие слои дают пустой раздел без ошибок. Источник данных — internal/logic (LoadSources/LoadWithDiagnostics), диагностика загрузки доступна для будущего экрана диагностики. Тесты: порядок, пустые слои, переопределения не дублируются в выдаче файлов. Часть задачи TSK-01MAVE0ST5TTZSTPDFATADZHHK.
