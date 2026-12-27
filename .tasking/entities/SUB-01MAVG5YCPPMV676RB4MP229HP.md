---
schema: 1
id: SUB-01MAVG5YCPPMV676RB4MP229HP
kind: subtask
title: Сервисный API списка исходников логики по слоям
priority: 10
parent: TSK-01MAVE0ST5TTZSTPDFATADZHHK
result: 'Сервисный API списка исходников реализован (коммит 1b7295d). Код: internal/logic экспортирует ListSources(options) ([]LayeredSource, []LoadIssue) — сбор исходников всех слоёв без построения движка (load order: builtin→personal→project, файлы по имени внутри слоя; нечитаемый каталог слоя даёт issue, а не ошибку). internal/storage/paths.go: константа LogicDirName = "logic" (по образцу списка canonical layout). internal/service/logic.go: Service.LogicSources() LogicSourceReport{Groups, Issues} — всегда три группы в порядке builtin/personal/project (отсутствующие слои дают пустой Files, а не пропадают), файлы с Name/Content/LineCount (LineCount по редакторской конвенции: завершающий newline не открывает новую строку), Issues проксируются из logic для будущего экрана диагностики; PersonalDir берётся из logic.DefaultPersonalDir() (XDG), ProjectDir из <root>/.tasking/logic. Тесты service/logic_test.go: порядок групп и сортировка файлов, контент и LineCount (включая trailing newline), пустые группы при отсутствии слоёв без ошибок, нечитаемый каталог personal → ровно один issue слоя personal и пустая группа. Проверки: gofmt, go vet, go test ./internal/{service,logic,storage}, go test -race ./internal/{service,logic}, go build ., полный go test ./... — все пройдены. Разблокирована SUB-01MAVG6B2W9SV6F0KJYJ0RE1E5 (TUI-экран списка исходников).'
created_at: 2026-12-27T10:19:15.22236067Z
updated_at: 2026-12-27T10:26:57.105621753Z
completed_at: 2026-12-27T10:26:57.105621753Z
reopened_at: null
deleted_at: null
---

Read-only API общего application service для экрана списка исходников логики: файлы всех трёх слоёв (base/personal/project) с содержимым или метаданными, детерминированный порядок (слои от base к project, файлы по имени внутри слоя), отсутствующие слои дают пустой раздел без ошибок. Источник данных — internal/logic (LoadSources/LoadWithDiagnostics), диагностика загрузки доступна для будущего экрана диагностики. Тесты: порядок, пустые слои, переопределения не дублируются в выдаче файлов. Часть задачи TSK-01MAVE0ST5TTZSTPDFATADZHHK.
