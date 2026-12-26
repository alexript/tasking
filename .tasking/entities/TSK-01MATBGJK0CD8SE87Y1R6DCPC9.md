---
schema: 1
id: TSK-01MATBGJK0CD8SE87Y1R6DCPC9
kind: task
title: Трёхслойная загрузка built-in < personal < project со слиянием
priority: 20
parent: STO-01MAPSTXQB523FQ8PNHXSFWP0A
depends_on:
    - TSK-01MATBG5FPGK5NM63VWYVHQ3WA
result: 'Трёхслойная загрузка реализована в internal/logic/layers.go: тип Layer (builtin < personal < project со стабильными String-именами), LayeredSource{Layer, Name, Content}, SourcesOptions{PersonalDir, ProjectDir} (пустая директория отключает слой), DefaultPersonalDir() ($XDG_CONFIG_HOME/tasking/logic по конвенции проекта, fallback ~/.config/tasking/logic), LoadSources() — детерминированный порядок (сортировка по имени внутри слоя через os.ReadDir, слои от низшего к высшему), LoadEngine() — загружает все слои в порядке, более высокий слой переопределяет одноимённые определения (подтверждено: project-переопределение logicClamp побеждает built-in). Отсутствующие каталоги слоёв дают пустой вклад, не ошибку; ошибки загрузки называют слой и файл. Тесты layers_test.go: порядок слоёв и файлов, приоритет переопределения, отключённые/отсутствующие слои, ошибка с именем слоя и файла, DefaultPersonalDir с XDG_CONFIG_HOME. Проверки: gofmt, go test ./..., go vet ./..., go build ., CGO_ENABLED=0 — статический бинарь — все пройдены. Коммит: dbd60fa.'
created_at: 2026-12-26T23:38:26.272823401Z
updated_at: 2026-12-26T23:45:52.832087638Z
completed_at: 2026-12-26T23:45:52.832087638Z
reopened_at: null
deleted_at: null
---

## Что сделать

Трёхслойная загрузка исходников логики: built-in (embed) < personal (папка logic в пользовательском XDG config Tasking) < project (.tasking/logic, версионируется). Детерминированный порядок файлов (сортировка по имени), конфликты одинаковых имён определений разрешаются более высоким слоем. Правила слияния слоёв описаны и покрыты тестами.

## Проверки

gofmt, go test ./... (порядок загрузки, конфликты имён, приоритет слоёв), go vet ./..., go build .
