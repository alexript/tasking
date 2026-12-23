---
schema: 1
id: BUG-01MAHB0WNZJJ4DJ0RM7K8WGTPG
kind: bug
title: Описание получает лишний завершающий \n после round-trip
priority: 50
parent: TSK-01MAHB0FWQHNYFAGRD5HSK3BYS
result: 'Исправлено в коммите 35d44b6. Введена каноническая нормализация тела Markdown: в памяти текст без завершающих \n (storage.NormalizeBodyText: normalizeNewlines + TrimRight), файл всегда заканчивается ровно одним \n. Парсеры (entity, regression plan/run, document) обрезают завершающий \n; marshal-функции канонизируют перед записью. Сервис канонизирует входы (Create/Update сущностей, CreateRegressionPlan/UpdateRegressionPlan, documents, RecordRegressionRun, CreateSubtaskBatch), поэтому no-op обновление с исходным значением (в том числе с хвостовым \n) больше не меняет version/UpdatedAt и не создаёт автокоммит. Тесты: internal/storage/body_text_test.go (NormalizeBodyText + round-trip для entity/plan/run/document), internal/service/description_roundtrip_test.go (no-op update entity и regression plan), обновлены существующие ожидания в storage/service/mcpserver/tui. gofmt, go test ./..., go test -race ./..., go vet, go build, coverage 83.5% — зелёные.'
created_at: 2026-12-23T11:36:42.431373912Z
updated_at: 2026-12-23T12:23:45.467784113Z
completed_at: 2026-12-23T12:23:45.467784113Z
reopened_at: null
deleted_at: null
---

Воспроизведено тестовым прогоном 2026-12-23: service.CreateRegressionPlan с Description "line one\nline two" возвращает сохранённый план с Description "line one\nline two\n"; то же для Service.Update сущности ("line one\nline two" → "line one\nline two\n"). Источник: marshalRegressionDocument гарантирует завершающий "\n" тела (internal/storage/regression.go:196-199), чтение возвращает всё после "---\n" (internal/storage/regression.go:221), TrimPrefix обрабатывает только ведущий перевод строки (internal/storage/markdown.go:106). Следствие: повторный no-op update с исходным значением считается изменением (candidate "abc" ≠ сохранённый "abc\n" в reflect.DeepEqual), UpdatedAt и digest меняются, Tasking создаёт лишний автокоммит. Ожидалось: запись и чтение описания идентичны.
