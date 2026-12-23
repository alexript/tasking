---
schema: 1
id: SUB-01MAHA7WW3T4R4TR6AEZGTGE18
kind: subtask
title: 'Форма плана: создание и редактирование'
priority: 500
parent: TSK-01MA4VC5EJEM89M1HAYR5C29CB
result: 'Реализовано (коммит 043ece0). RegressionPlanForm (internal/tui/regression_plan_form.go): создание плана из браузера регрессионных планов по Insert, редактирование из просмотра по e; поля title и description; сохранение через CreateRegressionPlan/UpdateRegressionPlan с ExpectedVersion, снятой при открытии формы — конфликт версии (storage.ErrVersionConflict) показывает ошибку и не затирает ввод. Пустой title подсвечивает label поля цветом Error и даёт error.title_required в статусе. Esc/Cancel с несохранёнными изменениями открывает модальное подтверждение (без изменений — закрывает сразу). Ctrl+P показывает Markdown preview черновика через detailsPanel (перерендер при resize); существующие cases попадают в preview. После сохранения браузер обновляется (Refresh), открытый просмотрщик перерендеривает title и Markdown (refreshRegressionViewer). Подсказки: хинт браузера (Insert/Enter/Esc) и хинт просмотрщика (e/Esc) — 6 новых ключей во всех 9 локалях через localetl, validate OK. Тесты SimulationScreen: TestRegressionPlanFormCreate (Insert-виринг, сохранение, обновление списка, статус), TestRegressionPlanFormEmptyTitleFieldError (prefill, field error, фикс), TestRegressionPlanFormDirtyConfirmAndConflict (e-виринг, dirty confirm cancel/confirm, конфликт версии с сохранением ввода, внешняя правка не потеряна, cases сохранены), TestRegressionPlanFormPreviewAndViewerRefresh (preview, refresh viewer и списка). Проверки: gofmt, go test ./..., go test -race ./internal/tui ./internal/service, go vet ./..., go build — зелёные; флаки TestUXDriverStartWithCanceledContextReleasesSession не связан с изменениями, зафиксирован BUG-01MAHB09FSN5CEMYWQKAP90MZ5. Попутно обнаружены и зафиксированы: BUG-01MAHAZBTJWD3A9B7S7Q3K1M9W (превью по ширине ~13), BUG-01MAHB0WNZJJ4DJ0RM7K8WGTPG (лишний \n описаний).'
created_at: 2026-12-23T11:23:03.427202906Z
updated_at: 2026-12-23T11:37:07.40832938Z
completed_at: 2026-12-23T11:37:07.40832938Z
reopened_at: null
deleted_at: null
---

Открыть форму создания плана из браузера регрессионных планов (Insert) и форму редактирования из просмотра плана (клавиша e): поля title и description. Сохранение через CreateRegressionPlan/UpdateRegressionPlan с ExpectedVersion, снятой при открытии формы; конфликт версии показывает ошибку и не затирает ввод. Пустой title подсвечивается field-level ошибкой. Esc/Cancel при несохранённых изменениях требует подтверждения. Ctrl+P показывает Markdown preview текущего ввода. После сохранения список планов в браузере обновляется. Локали en-US и ru-RU через localetl, тесты TUI через SimulationScreen.

<!-- tasking-decompose:fingerprint=48870e834299553075ac5e1788f13eab0337d46319f276ecc71bc81318827f61:index=0 -->
