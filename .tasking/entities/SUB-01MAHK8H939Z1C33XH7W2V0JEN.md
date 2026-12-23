---
schema: 1
id: SUB-01MAHK8H939Z1C33XH7W2V0JEN
kind: subtask
title: Темы, Nerd Font и locales для regression экранов
priority: 520
parent: TSK-01MA4VC5KN3QS3BFGK8TB3R00V
created_at: 2026-12-23T14:00:41.507827724Z
updated_at: 2026-12-23T14:00:41.507827724Z
completed_at: null
reopened_at: null
deleted_at: null
---

Все regression экраны (браузер, форма, viewer, run) используют семантические цвета ColorTheme вместо жёстких, символы через symbolTitle с учётом Nerd Font, все строки через l10n в en-US и ru-RU (go run ./cmd/localetl validate). Тесты: цвета не задаются напрямую, локали согласованы.

<!-- tasking-decompose:fingerprint=9e29d4e9cab0daeb7d3c4ebbe3e428a576e20778a9e2a85e372cb65f5b887982:index=2 -->
