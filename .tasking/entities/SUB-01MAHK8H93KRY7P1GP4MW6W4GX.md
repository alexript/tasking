---
schema: 1
id: SUB-01MAHK8H93KRY7P1GP4MW6W4GX
kind: subtask
title: Удаление и restore плана в TUI
priority: 480
parent: TSK-01MA4VC5KN3QS3BFGK8TB3R00V
depends_on:
    - SUB-01MAHK8H936RH17ZVBGZAGEQ6J
result: 'Удаление и restore плана регрессий в TUI (коммит 92be7d2). Delete в браузере (Layout capture) и в viewer открывает подтверждение (страница regression-plan-delete, Esc отмена) и вызывает DeleteRegressionPlan с ExpectedVersion; после удаления план исчезает из списка, статус показывает «Regression plan deleted». Удалённый план: viewer остаётся открытым в read-only — баннер ошибки, суффикс «deleted» в заголовке, подсказка «u restore · Esc close», клавиши e/r отклоняются сообщением «Plan is deleted: editing and running are unavailable»; повторный Delete — no-op. Run-экран: ShowRegressionRun отклоняет удалённый план; открытый экран при внешнем soft-delete переводится в readOnly (метка в header, подсказка, блокировка статусов и заметки), внешний restore возвращает редактирование (syncPlanState). u в viewer восстанавливает план: список снова показывает план, редактирование и запуск доступны. Watcher: soft-delete больше не закрывает экраны (только физическое Removed закрывает). Завершение родителя не блокирует запуск (тест), состояние entity/readiness не меняется (тест). Локали en-US/ru-RU (8 новых ключей + обновлённые подсказки) через localetl, validate OK. Тесты SimulationScreen: regressions_delete_test.go (3 теста), обновлён regressions_watch_test.go (viewer read-only + run readOnly/restore через watcher). gofmt, go test ./..., -race, vet, build — чисто; покрытие 83.4%.'
created_at: 2026-12-23T14:00:41.507827724Z
updated_at: 2026-12-23T14:24:59.449995637Z
completed_at: 2026-12-23T14:24:59.449995637Z
reopened_at: null
deleted_at: null
---

Клавиша Delete с подтверждением в браузере и viewer удаляет план (DeleteRegressionPlan с ExpectedVersion); удалённый план делает run-экран и viewer read-only с понятным сообщением (запуск/редактирование отклоняются); restore возвращает редактирование и план снова виден в списке; завершение родителя не блокирует запуск; состояние entity readiness/completion не изменяется. Тесты SimulationScreen.

<!-- tasking-decompose:fingerprint=9e29d4e9cab0daeb7d3c4ebbe3e428a576e20778a9e2a85e372cb65f5b887982:index=1 -->
