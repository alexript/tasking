---
schema: 1
id: BUG-01MAYARQ7M7E1HXYTXS08E42VT
kind: bug
title: Versioned UX baseline не replayable без XDG report
priority: 20
parent: TSK-01MAXZ2NKWJ1DPRYGEW38YM69A
created_at: 2026-12-28T12:42:22.324854143Z
updated_at: 2026-12-28T12:42:22.324854143Z
completed_at: null
reopened_at: null
deleted_at: null
---

При проверке затронутых Details вызван `tasking_ux_replay` с `report_id=RPT-01MAT4ZKM7MF43PWGPVKMB0KJK`, взятым из `source_report_id` существующего baseline `.tasking/ux/baselines/ready-work-empty-refresh.json`. Получена ошибка `invalid_argument: load report RPT-01MAT4ZKM7MF43PWGPVKMB0KJK: ux report not found`. Сам baseline с встроенным report и action log присутствует в репозитории, но не может быть воспроизведён по сохранённому идентификатору после очистки/переноса XDG state. Это блокирует штатную проверку и fresh-run актуализацию baseline. Нужно обеспечить replay непосредственно из versioned baseline (например, по стабильному имени или встроенному отчёту) либо явный поддерживаемый способ восстановления исходного report, и покрыть переносимость тестом.
