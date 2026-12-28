---
schema: 1
id: BUG-01MAYARQ7M7E1HXYTXS08E42VT
kind: bug
title: Versioned UX baseline не replayable без XDG report
priority: 20
parent: TSK-01MAXZ2NKWJ1DPRYGEW38YM69A
result: 'Добавлен BaselineStore.LoadReport: загрузка embedded Report по стабильному имени baseline или source_report_id, детерминированный обход .json, строгое декодирование, проверка metadata и Report.Validate. ReplayReportWithProgress использует versioned baseline только при ErrReportNotFound/os.ErrNotExist; ошибки повреждённого XDG report не маскируются. Тест TestReplayReportLoadsVersionedBaselineWithoutRun удаляет исходный ZIP и успешно выполняет обе адресации, сохраняя replay_of_report_id. Реальная проверка через MCP: прежде отсутствующий RPT-01MAT4ZKM7MF43PWGPVKMB0KJK теперь загружен из ready-work-empty-refresh и завершён как RPT-01MAYD7QVTWX2CZ2SW83M3JT64 (8 шагов, end_reason=finished); исходная ошибка ux report not found устранена. Обновлены docs/mcp-server.md, docs/keyboard-controls.md, описание MCP tool и ReplayReport. Пройдены gofmt, go test ./..., go test -race ./..., go vet ./..., go build .; покрытие 84.7%, internal/ux 81.0%. Коммит 8e2c9c5 (fix(ux): replay versioned baselines without runs).'
created_at: 2026-12-28T12:42:22.324854143Z
updated_at: 2026-12-28T13:34:16.899350368Z
completed_at: 2026-12-28T13:34:16.899350368Z
reopened_at: null
deleted_at: null
---

При проверке затронутых Details вызван `tasking_ux_replay` с `report_id=RPT-01MAT4ZKM7MF43PWGPVKMB0KJK`, взятым из `source_report_id` существующего baseline `.tasking/ux/baselines/ready-work-empty-refresh.json`. Получена ошибка `invalid_argument: load report RPT-01MAT4ZKM7MF43PWGPVKMB0KJK: ux report not found`. Сам baseline с встроенным report и action log присутствует в репозитории, но не может быть воспроизведён по сохранённому идентификатору после очистки/переноса XDG state. Это блокирует штатную проверку и fresh-run актуализацию baseline. Нужно обеспечить replay непосредственно из versioned baseline (например, по стабильному имени или встроенному отчёту) либо явный поддерживаемый способ восстановления исходного report, и покрыть переносимость тестом.
