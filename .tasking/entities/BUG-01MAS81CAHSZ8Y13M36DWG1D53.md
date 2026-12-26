---
schema: 1
id: BUG-01MAS81CAHSZ8Y13M36DWG1D53
kind: bug
title: 'Regression plan: панель cases недостижима клавиатурой — «n add» работает только после клика мышью'
priority: 40
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
created_at: 2026-12-26T13:18:28.177947884Z
updated_at: 2026-12-26T13:18:28.177947884Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Проблема

В UX-сессии regression-plan-newcomer (сессия UXS-01MAS7AR7WTKDDTS95VE04QYKW, отчёт RPT-01MAS7AR7WTKDDTS95VE04QYKW, finding FND-000001, severity high) выявлено: в форме плана (regression-plan-form) панель cases не входит в цикл фокуса. Клавиша n («n add» в подсказках статусной строки) не добавляет кейс, когда фокус в полях Title/Description или на кнопках Save/Cancel (шаги 11, 16, 18 без изменений состояния). Tab проходит только по полям формы и кнопкам. Кейс удалось добавить только кликом мышью по панели cases (шаги 19–20), после чего n/Enter заработали.

## Влияние

Пользователь клавиатуры не может добавить кейс в регрессионный план: единственный рабочий путь — мышь. Подсказка «n add» видна всегда, но клавиша молча игнорируется — ложное обещание интерфейса и блокер для keyboard-only сценариев.

## Направление исправления

Включить cases-панель в цикл фокуса (Tab) формы плана либо обрабатывать n/Enter/Del/Ctrl+D в InputCapture экрана независимо от того, на каком элементе формы фокус. Добавить SimulationScreen-тест: n добавляет кейс при фокусе в поле Title без клика мышью.
