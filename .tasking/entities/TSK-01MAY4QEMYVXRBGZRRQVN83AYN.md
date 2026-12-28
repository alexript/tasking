---
schema: 1
id: TSK-01MAY4QEMYVXRBGZRRQVN83AYN
kind: task
title: Маппинг клавиш и InputCapture
priority: 4000
parent: STO-01MAY4PKYNWHAY5W3RE8SSH71H
depends_on:
    - TSK-01MAY4QE882CFHPZT2W5A09A89
created_at: 2026-12-28T10:56:49.310407553Z
updated_at: 2026-12-28T10:57:07.61183023Z
completed_at: null
reopened_at: null
deleted_at: null
---

Маппинг tcell.EventKey → key-коды gomacs (сохранить их enum и семантику Ctrl/Meta) и подключение через tview InputCapture; Tab/Esc/Alt-клавиши редактора не должны перехватывать навигацию TUI; модификаторы Windows/macOS проверить на SimulationScreen.
