---
schema: 1
id: BUG-01MAS81CAHSZ8Y13M36DWG1D53
kind: bug
title: 'Regression plan: панель cases недостижима клавиатурой — «n add» работает только после клика мышью'
priority: 40
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: 'Исправлено в коммите 776db74. Причина: inputCapture формы плана (internal/tui/regression_plan_form.go) обрабатывал n/Ctrl+D/Delete/Ctrl+Up/Down только при фокусе на панели cases, поэтому с кнопок Save/Cancel клавиши молча игнорировались при постоянно видимой подсказке «n add»; панель была достижима только длинным циклом Tab (4 нажатия от Title). Изменения: (1) шорткаты кейсов теперь работают всегда, когда фокус не в текстовом поле — cases-панель, кнопки формы, любой control без rune-ввода (caseKeysApply); Title/Description по-прежнему получают свои руны для набора текста (глобальный перехват n в текстовых полях не делался намеренно — он сломал бы ввод; это отклонение от буквальной формулировки теста в репорте); (2) Shift+Tab на поле Title переводит фокус сразу на cases-панель (обратный цикл фокуса). Тест TestRegressionPlanFormCaseShortcutsWorkWithoutMouse: n с кнопки Cancel добавляет кейс, Backtab с Title фокусирует cases, n в Title/Description проходит в текст. Проверки: go test ./... (весь пакет tui), go vet, go build — зелёно. docs/keyboard-controls.md актуализирован. UX-baseline regression-plan-newcomer не затронут: его шаги Tab (8–17) идут по неизменённому пути, Backtab-переходы — не с Title; логика Tab не менялась.'
created_at: 2026-12-26T13:18:28.177947884Z
updated_at: 2026-12-26T15:33:47.407150743Z
completed_at: 2026-12-26T15:33:47.407150743Z
reopened_at: null
deleted_at: null
---

## Проблема

В UX-сессии regression-plan-newcomer (сессия UXS-01MAS7AR7WTKDDTS95VE04QYKW, отчёт RPT-01MAS7AR7WTKDDTS95VE04QYKW, finding FND-000001, severity high) выявлено: в форме плана (regression-plan-form) панель cases не входит в цикл фокуса. Клавиша n («n add» в подсказках статусной строки) не добавляет кейс, когда фокус в полях Title/Description или на кнопках Save/Cancel (шаги 11, 16, 18 без изменений состояния). Tab проходит только по полям формы и кнопкам. Кейс удалось добавить только кликом мышью по панели cases (шаги 19–20), после чего n/Enter заработали.

## Влияние

Пользователь клавиатуры не может добавить кейс в регрессионный план: единственный рабочий путь — мышь. Подсказка «n add» видна всегда, но клавиша молча игнорируется — ложное обещание интерфейса и блокер для keyboard-only сценариев.

## Направление исправления

Включить cases-панель в цикл фокуса (Tab) формы плана либо обрабатывать n/Enter/Del/Ctrl+D в InputCapture экрана независимо от того, на каком элементе формы фокус. Добавить SimulationScreen-тест: n добавляет кейс при фокусе в поле Title без клика мышью.
