---
schema: 1
id: SUB-01MAHJCAA2ABXX1HTQ1C1DZETN
kind: subtask
title: Итоговый summary и запись запуска
priority: 510
parent: TSK-01MA4VC5HDY620P37AFHQEPF4Y
depends_on:
    - SUB-01MAHJCAA28E193KBKJJ5N3DK9
result: Реализовано, коммит 09cf7fa. n после последнего enabled case открывает RegressionRunSummaryScreen с автогенерированным Markdown (case, статус, заметка, counts/overall); summary редактируется, Esc возвращает к cases без потери ввода, Ctrl+S вызывает RecordRegressionRun с ExpectedVersion и StartedAt, снятыми при открытии run. Конфликт версии показывает локализованную ошибку и сохраняет results/summary. После записи закрываются run/summary, обновляются outcome браузера и viewer. Добавлены 4 ключа во все 9 локалей, README и руководство записи демо; docs/demo.tape/demo.gif перезаписаны и проверены по кадрам. SimulationScreen-тесты покрывают генерацию, редактирование, запись, timestamps/results, outcome и конфликт. go test ./..., go vet ./..., go build ., localetl validate — успешно; race недоступен на windows/arm64.
created_at: 2026-12-23T13:45:16.866627333Z
updated_at: 2026-12-24T02:31:07.8760193Z
completed_at: 2026-12-24T02:31:07.8760193Z
reopened_at: null
deleted_at: null
---

После прохода всех enabled cases экран показывает итоговый Markdown summary: автогенерация из результатов (case, статус, заметка) с возможностью правки. Сохранение через RecordRegressionRun с expected_version плана, снятой при открытии экрана; конфликт версии показывает понятную ошибку и сохраняет ввод. После успешной записи outcome в браузере и просмотрщике обновляется, экран выполнения закрывается. Тесты SimulationScreen.

<!-- tasking-decompose:fingerprint=5c41c3ec279f272410e8e5e5befc7ad2943af8a5512baf1bc75d51746322f87a:index=1 -->
