---
schema: 1
id: TSK-01MA4T87NK64H6G8NJ2QNB8K7Z
kind: task
title: Пользовательские шаблоны и preview
priority: 0
parent: STO-01MA4T5D7H8GXQX7X1J42B6XYP
result: 'В `internal/config/templates.go` реализованы typed `MessageTemplateContext` с Operation/Kind/ID/Title/Paths/Count/ChangeSummary и ID-группами, preview fixtures и безопасный Go `text/template` renderer без пользовательских функций. `missingkey=error`, parse+execute validation отклоняют syntax/unknown fields, пустой шаблон/результат и subject длиннее 72 Unicode-символов. Проверка вызывается для каждого effective/per-operation override при Load и перед Save во всех слоях. `service.RenderMessage` применяет override или built-in default и добавляет structured body; `PreviewMessage` возвращает operation, template, rendered example и источник default/активного слоя. Settings содержит выбор операции и Preview: несохранённый override показывает source `editor`, сохранённый — его layer, built-in — `default`; ошибки preview не меняют конфигурацию. Ошибка rendering в write builder использует существующий `GitCommitError`/pending-путь без отката resource write. README и PLAN документируют typed fields и ограничения. Тесты покрывают все ошибки валидации, Save rejection, custom fields/body, CLI/default/editor preview source и TUI. Пройдены `go test ./...`, `go test -race ./...`, `go vet ./...`, `go build .`; покрытие 84.3%.'
created_at: 2026-12-18T14:52:44.083078935Z
updated_at: 2026-12-18T17:39:53.640934095Z
completed_at: 2026-12-18T17:39:53.640934095Z
deleted_at: null
---

Реализовать безопасные Go templates с typed context Operation/Kind/ID/Title/Paths/Count/ChangeSummary и per-operation overrides. Проверять синтаксис, неизвестные поля, пустой результат и слишком длинный subject до сохранения; preview показывает пример для выбранной операции и источник активного шаблона, ошибка не прерывает resource write и попадает в pending diagnostics.
