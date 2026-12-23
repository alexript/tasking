---
schema: 1
id: BUG-01MAHB0WNZJJ4DJ0RM7K8WGTPG
kind: bug
title: Описание получает лишний завершающий \n после round-trip
priority: 50
parent: TSK-01MAHB0FWQHNYFAGRD5HSK3BYS
created_at: 2026-12-23T11:36:42.431373912Z
updated_at: 2026-12-23T11:36:42.431373912Z
completed_at: null
reopened_at: null
deleted_at: null
---

Воспроизведено тестовым прогоном 2026-12-23: service.CreateRegressionPlan с Description "line one\nline two" возвращает сохранённый план с Description "line one\nline two\n"; то же для Service.Update сущности ("line one\nline two" → "line one\nline two\n"). Источник: marshalRegressionDocument гарантирует завершающий "\n" тела (internal/storage/regression.go:196-199), чтение возвращает всё после "---\n" (internal/storage/regression.go:221), TrimPrefix обрабатывает только ведущий перевод строки (internal/storage/markdown.go:106). Следствие: повторный no-op update с исходным значением считается изменением (candidate "abc" ≠ сохранённый "abc\n" в reflect.DeepEqual), UpdatedAt и digest меняются, Tasking создаёт лишний автокоммит. Ожидалось: запись и чтение описания идентичны.
