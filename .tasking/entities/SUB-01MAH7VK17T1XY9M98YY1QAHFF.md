---
schema: 1
id: SUB-01MAH7VK17T1XY9M98YY1QAHFF
kind: subtask
title: Подсказка доступности для epic/story
priority: 520
parent: TSK-01MA4VC5C3SCS78DX8HRR12KDZ
depends_on:
    - SUB-01MAH7VK175G31G2KQQGVX1XZP
result: 'Реализована подсказка доступности regression plans для epic/story (родитель TSK-01MA4VC5C3SCS78DX8HRR12KDZ, коммит febae5e). Действие regression.list (клавиша g) в Run проверяет вид выбранной сущности через Service.Get: для kind без CanHaveRelations (epic, story, а также отсутствующая сущность) браузер не открывается, в статус-строке показывается понятная подсказка tui.regression_unavailable_kind («Regression plans are available for tasks, subtasks, and bugs only»); для task/subtask/bug поведение прежнее. Ключ добавлен во все 9 локалей через localetl (validate OK: 716 ключей), включён в контракт-список regressionL10nKeys. README дополнен: на epic/story клавиша g показывает подсказку вместо открытия браузера. Тест TestRegressionPlansUnavailableForEpicAndStory (SimulationScreen-паттерн handleKey): для epic и story браузер не открывается (activeRegressions == nil) и статус равен подсказке. go test ./..., go vet, go build, go test -race ./internal/tui — зелёные. Затруднений с tasking не зафиксировано.'
created_at: 2026-12-23T10:41:22.983744202Z
updated_at: 2026-12-24T11:21:01.060418794Z
completed_at: 2026-12-24T11:21:01.060418794Z
reopened_at: null
deleted_at: null
---

Для epic/story действие Regression plans недоступно: при нажатии клавиши показать понятную подсказку в статус-строке и не открывать браузер. Тест на оба типа сущностей.

<!-- tasking-decompose:fingerprint=b955d968e1e9f5b7285938ee8beab4d50e7b2f072b6fbd8d237d3b62e61d323d:index=2 -->
