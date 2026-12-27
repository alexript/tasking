---
schema: 1
id: TSK-01MATBH86MQNGRAZYHZ6NVKZ91
kind: task
title: Повторная загрузка слоёв логики по требованию (reload)
priority: 40
parent: STO-01MAPSTXQB523FQ8PNHXSFWP0A
depends_on:
    - TSK-01MATBGJK0CD8SE87Y1R6DCPC9
result: 'Повторная загрузка реализована в internal/logic/reload.go: Reloader{options} с NewReloader (первая загрузка), Engine()/Issues() (конкурентный доступ под RWMutex), Reload() — пересобирает Engine через LoadWithDiagnostics с теми же правилами слияния и диагностики; подхватывает правки редактора и внешние изменения personal/project каталогов без перезапуска процесса. Тесты: TestReloaderPicksUpLayerChanges (внешняя правка невидима до Reload, после Reload — новое поведение), TestReloaderRefreshesIssues (битый файл после Reload даёт issue для файла, прошлое определение перестаёт действовать, built-in fallback работает). Проверки: gofmt, go test ./..., go vet ./..., go build ., CGO_ENABLED=0 — статический бинарь — все пройдены. Коммит: a1d717c. История «Хранилище исходников логики и слои загрузки» выполнена целиком (4 задачи).'
created_at: 2026-12-26T23:38:48.404864275Z
updated_at: 2026-12-27T00:16:26.61066619Z
completed_at: 2026-12-27T00:16:26.61066619Z
reopened_at: null
deleted_at: null
---

## Что сделать

Повторная загрузка исходников логики по требованию без перезапуска процесса: перечитывает все три слоя (embed + personal + project), применяет те же правила слияния и диагностики. Для редактора и подхвата внешних изменений.

## Проверки

gofmt, go test ./... (reload меняет поведение после правки файлов слоя), go vet ./..., go build .
