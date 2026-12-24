---
schema: 1
id: SUB-01MAJCC94BVPN58NVHFHAK8RFW
kind: subtask
title: Форма regression case и валидация
priority: 511
parent: TSK-01MA4VC5EJEM89M1HAYR5C29CB
depends_on:
    - SUB-01MAHA7WW39NQDTANT0BRGZM2E
result: 'Реализована отдельная форма редактирования regression case (internal/tui/regression_case_form.go): поля title, preconditions, steps (многострочно, TextArea 5 строк, prefill с видимого верха), expected, priority, enabled. Enter на списке cases плана открывает редактор (plan.Cases.SetSelectedFunc + editCase), новый screen binding regression.case.edit (Enter) с подсказкой в hints/help, ключи action/tui/mode локализованы во все 9 локалей через localetl (validate OK). Field-level ошибки для включённого кейса без title/expected/steps и для неверного priority (error.priority_nonnegative) помечают label цветом Error и показывают понятное сообщение в статусе; повторный ввод после ошибки работает. Save пишет изменения в список формы плана (f.plan.cases[index] + refreshCases, ID сохраняется) и не персистит план до сохранения самой формы; Cancel/Esc возвращает на форму плана без потери её ввода, фокус восстанавливается на список cases. Тема: ApplyTheme стилизует форму, focusHelpReturn знает regression-case-form; контракт-тест локалей дополнен новыми ключами. Тесты SimulationScreen (regression_case_form_test.go): редактирование и сохранение через Enter/редактор с проверкой рендера, три field-error пути + priority + disabled-кейс, отмена с сохранностью ввода плана. Пройдены go test ./..., go test -race ./..., go vet ./..., go build ., coverage 83.7% (check-coverage OK). Попутно обнаружен и зафиксирован BUG-01MAKN7VHKZ1GM4DB7N0TJK0JG: заголовок показывает сырые mode.* ключи на экранах без локализации режима.'
created_at: 2026-12-23T21:19:38.6359063Z
updated_at: 2026-12-24T09:15:39.51007394Z
completed_at: 2026-12-24T09:15:39.51007394Z
reopened_at: null
deleted_at: null
---

Добавить отдельную форму редактирования regression case с полями title, preconditions, steps (многострочно), expected, priority, enabled. Реализовать field-level ошибки для enabled case без title, expected или steps, сохранение изменений в список формы плана и отмену без потери остального ввода. Тесты SimulationScreen.
