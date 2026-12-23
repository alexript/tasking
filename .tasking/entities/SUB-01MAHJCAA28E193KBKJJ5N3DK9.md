---
schema: 1
id: SUB-01MAHJCAA28E193KBKJJ5N3DK9
kind: subtask
title: 'Экран выполнения: навигация, статусы, заметки'
priority: 500
parent: TSK-01MA4VC5HDY620P37AFHQEPF4Y
result: 'Реализовано (коммит 9cb88a6). RegressionRunScreen (internal/tui/regression_run.go): клавиша r в просмотрщике плана открывает экран выполнения — поочерёдный проход всех cases в порядке плана со списком слева (статус с семантическим цветом + заголовок, disabled помечены) и деталями выбранного кейса справа (preconditions, steps, expected). Статусы pass/fail/blocked/skipped по клавишам p/f/b/s, заметка через поле Note (Tab — фокус, ввод сразу пишется в черновик), переходы n/Shift+Tab и прямая навигация Up/Down/кликом. Disabled cases фиксированы skipped: статус-клавиши отклоняются с сообщением, поле заметки выключено. Шапка постоянно показывает case i/N, counts (pass/fail/blocked/skipped/not run) и overall через service.SummarizeRegressionRun. Esc при несохранённых изменениях открывает подтверждение (close without saving/cancel), Cancel не меняет state; чистое закрытие — сразу. Запись run не выполняется (следующая подзадача). 9 новых ключей локалей во всех 9 локалях через localetl (validate OK), обновлён хинт просмотрщика (r запуск). Тесты SimulationScreen: TestRegressionRunScreenWalkAndDraft, TestRegressionRunScreenCleanClose, TestRegressionRunScreenNoCases. Проверки: gofmt, go test ./..., go test -race ./internal/tui ./internal/service, go vet, go build, coverage 83.5% — зелёные. Попутно исправлен накопительный баг шапки (fmt.Fprintf в TextView аппендил текст).'
created_at: 2026-12-23T13:45:16.866627333Z
updated_at: 2026-12-23T13:58:07.982023692Z
completed_at: 2026-12-23T13:58:07.982023692Z
reopened_at: null
deleted_at: null
---

Из просмотрщика плана клавиша r открывает экран выполнения: поочерёдный проход enabled cases в порядке плана с preconditions, steps и expected; выбор статуса pass/fail/blocked/skipped (p/f/b/s), заметка к результату, переходы next/prev и прямая навигация по списку cases; disabled cases фиксированы skipped и не редактируются. Текущие counts и overall status видны постоянно, Esc с несохранёнными изменениями требует подтверждения, Cancel не меняет state. Запись run не выполняется. Локали en-US и ru-RU через localetl, тесты TUI через SimulationScreen.

<!-- tasking-decompose:fingerprint=5c41c3ec279f272410e8e5e5befc7ad2943af8a5512baf1bc75d51746322f87a:index=0 -->
