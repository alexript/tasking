---
schema: 1
id: SUB-01MAHK8H939Z1C33XH7W2V0JEN
kind: subtask
title: Темы, Nerd Font и locales для regression экранов
priority: 490
parent: TSK-01MA4VC5KN3QS3BFGK8TB3R00V
result: 'Коммит f295995. Regression-экраны (браузер, форма, viewer, run) уже использовали семантические ColorTheme-цвета, symbolTitle с иконкой ActionRegressions и l10n — проверено по исходникам; добавлен контракт-тест internal/tui/regression_theme_test.go: (1) regressionStatusColor следует теме в dark и light (Accent/Error/Highlight/Muted), (2) баннер удалённого плана несёт цвет Error активной темы, (3) все 51 ключей локалей экранов разрешаются в en-US и ru-RU, (4) заголовок браузера содержит иконку регрессий при nerdfont=always и чистый текст при never. go run ./cmd/localetl validate: OK, 9 локалей по 620 ключей, missing нет. go test ./..., race (tui+l10n), vet, build, coverage 83.4% (минимум 60%) — пройдены.'
created_at: 2026-12-23T14:00:41.507827724Z
updated_at: 2026-12-23T14:34:15.482357338Z
completed_at: 2026-12-23T14:34:15.482357338Z
reopened_at: null
deleted_at: null
---

Все regression экраны (браузер, форма, viewer, run) используют семантические цвета ColorTheme вместо жёстких, символы через symbolTitle с учётом Nerd Font, все строки через l10n в en-US и ru-RU (go run ./cmd/localetl validate). Тесты: цвета не задаются напрямую, локали согласованы.

<!-- tasking-decompose:fingerprint=9e29d4e9cab0daeb7d3c4ebbe3e428a576e20778a9e2a85e372cb65f5b887982:index=2 -->
