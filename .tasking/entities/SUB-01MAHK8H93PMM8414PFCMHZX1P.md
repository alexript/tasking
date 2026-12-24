---
schema: 1
id: SUB-01MAHK8H93PMM8414PFCMHZX1P
kind: subtask
title: Help и активные bindings regression экранов
priority: 510
parent: TSK-01MA4VC5KN3QS3BFGK8TB3R00V
depends_on:
    - SUB-01MAHK8H939Z1C33XH7W2V0JEN
result: 'Выполнено, коммит c0d5933. ActionRegistry получил ScreenBinding — контекстные bindings overlay-экранов с предикатом Available; Hints() добавляет их, пока соответствующая страница активна. Зарегистрированы bindings regression-экранов (browser/viewer/run/summary/form) с корректной видимостью: viewer-удаление/запуск/правка скрываются для удалённого плана, run-статусы — в read-only. ''?'' открывает Help из всех regression-экранов (кроме текстовых полей), закрытие Help возвращает на исходный экран с восстановлением фокуса. setMode обновляет статус-подсказки под активный режим, не затирая ожидающее сообщение/ошибку. Footer/form подсказки приведены к фактическим клавишам: run-hint дополнен Shift+Tab prev и полным циклом Tab, переведены браузерный и viewer-хинты (7 локалей), в deleted-варианте восстановлен потерянный «Tab preview». 16 новых l10n-ключей во всех 9 локалях через localetl (validate OK). Тесты SimulationScreen: regressions_help_test.go — help с browser/viewer/run/form перечисляет bindings, Esc возвращает фокус, scoping по deleted/readOnly, ''?'' в полях ввода и summary-редакторе остаётся текстом. go test/race/vet/build/coverage (83.6%) — зелёные; README дополнен.'
created_at: 2026-12-23T14:00:41.507827724Z
updated_at: 2026-12-24T08:43:29.628452777Z
completed_at: 2026-12-24T08:43:29.628452777Z
reopened_at: null
deleted_at: null
---

Bindings regression экранов доступны в Help (Actions.Hints учитывает активные bindings regression экранов), footer hints и подсказки форм соответствуют фактическим клавишам, включая новые delete/restore. Тесты SimulationScreen: help открывается с regression экрана и перечисляет его bindings.

<!-- tasking-decompose:fingerprint=9e29d4e9cab0daeb7d3c4ebbe3e428a576e20778a9e2a85e372cb65f5b887982:index=3 -->
