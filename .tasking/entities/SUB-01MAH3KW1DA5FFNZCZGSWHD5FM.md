---
schema: 1
id: SUB-01MAH3KW1DA5FFNZCZGSWHD5FM
kind: subtask
title: TUI replay из baseline browser
priority: 500
parent: TSK-01MA4RB3PK4ZWZ2V0WGBJP88H0
depends_on:
    - SUB-01MAH3JNQWFZG3CBFMTBHPW183
created_at: 2026-12-23T09:27:15.757356789Z
updated_at: 2026-12-23T09:27:59.188546836Z
completed_at: null
reopened_at: null
deleted_at: null
---

Клавиша r в TUI-просмотре baseline запускает replay source-отчёта через изолированную сессию TUI-драйвера; итог (goal, сравнение критериев, steps, end reason, новый report id) показывается read-only экраном; при активной smoke-сессии запуск отклоняется с понятным сообщением; менеджер сессии закрывается после прогона.
